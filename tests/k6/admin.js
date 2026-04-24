import http from "k6/http";
import { check, sleep } from "k6";
import { BASE_URL, smokeOptions } from "./config.js";

// Admin tests run as smoke — low VUs, validate auth + endpoints work.
export const options = {
  ...smokeOptions,
  thresholds: {
    http_req_duration: ["p(95)<500"],
    http_req_failed: ["rate<0.10"],
  },
};

export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({
      email: __ENV.ADMIN_EMAIL || "admin@iqmalrpedia.com",
      password: __ENV.ADMIN_PASSWORD || "password123",
    }),
    { headers: { "Content-Type": "application/json" } }
  );
  const token = JSON.parse(loginRes.body).data?.tokens?.access_token;
  if (!token) throw new Error("Failed to authenticate admin");
  return { token };
}

export default function (data) {
  const h = {
    Authorization: `Bearer ${data.token}`,
  };

  // Dashboard stats
  const statsRes = http.get(`${BASE_URL}/api/v1/admin/dashboard`, { headers: h });
  check(statsRes, {
    "dashboard 200": (r) => r.status === 200,
  });

  // List users
  const usersRes = http.get(`${BASE_URL}/api/v1/admin/users?page=1&limit=10`, { headers: h });
  check(usersRes, {
    "users list 200": (r) => r.status === 200,
  });

  // List vendors
  const vendorsRes = http.get(`${BASE_URL}/api/v1/admin/vendors?page=1&limit=10`, { headers: h });
  check(vendorsRes, {
    "vendors list 200": (r) => r.status === 200,
  });

  sleep(1);
}
