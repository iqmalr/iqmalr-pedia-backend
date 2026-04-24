import http from "k6/http";
import { check, sleep } from "k6";
import { BASE_URL, loadOptions } from "./config.js";

export const options = {
  ...loadOptions,
  thresholds: {
    http_req_duration: ["p(95)<500"],
    http_req_failed: ["rate<0.05"],
  },
};

// Login as vendor user.
export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({
      email: __ENV.VENDOR_EMAIL || "vendor.tokopedia-official@example.com",
      password: __ENV.VENDOR_PASSWORD || "password123",
    }),
    { headers: { "Content-Type": "application/json" } }
  );
  const data = JSON.parse(loginRes.body).data;
  const token = data?.tokens?.access_token;
  if (!token) throw new Error("Failed to authenticate vendor");
  return { token };
}

export default function (data) {
  const h = {
    "Content-Type": "application/json",
    Authorization: `Bearer ${data.token}`,
  };

  // Get vendor profile
  const profileRes = http.get(`${BASE_URL}/api/v1/vendors/me`, { headers: h });
  check(profileRes, {
    "vendor profile 200": (r) => r.status === 200,
    "has store name": (r) => {
      try {
        return !!JSON.parse(r.body).data?.name;
      } catch {
        return false;
      }
    },
  });

  // List vendor products
  const productsRes = http.get(`${BASE_URL}/api/v1/vendors/me/products?limit=10`, { headers: h });
  check(productsRes, {
    "vendor products 200": (r) => r.status === 200,
  });

  sleep(0.5);
}
