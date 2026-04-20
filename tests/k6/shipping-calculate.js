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

// Authenticate once in setup and reuse the token.
export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({
      email: __ENV.TEST_EMAIL || "testuser@example.com",
      password: __ENV.TEST_PASSWORD || "Password123!",
    }),
    { headers: { "Content-Type": "application/json" } }
  );

  const token = JSON.parse(loginRes.body).data?.access_token;
  if (!token) {
    throw new Error("Failed to authenticate for shipping test");
  }
  return { token };
}

// Sample city pairs for variation.
const ROUTES = [
  { origin: "152", dest: "444" },  // Jakarta → Bandung
  { origin: "152", dest: "398" },  // Jakarta → Semarang
  { origin: "444", dest: "501" },  // Bandung → Yogyakarta
  { origin: "152", dest: "39" },   // Jakarta → Bali (Denpasar)
];

export default function (data) {
  const route = ROUTES[Math.floor(Math.random() * ROUTES.length)];
  const weight = Math.floor(Math.random() * 5000) + 500; // 500g - 5.5kg

  const payload = JSON.stringify({
    origin: { cityId: route.origin, district: "", postalCode: "" },
    destination: { cityId: route.dest, district: "", postalCode: "" },
    items: [{ weight, length: 20, width: 15, height: 10 }],
    itemValue: 500000,
  });

  const res = http.post(`${BASE_URL}/api/v1/shipping/calculate`, payload, {
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${data.token}`,
    },
  });

  check(res, {
    "status is 200": (r) => r.status === 200,
    "has shipping options": (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data && body.data.options && body.data.options.length > 0;
      } catch {
        return false;
      }
    },
    "response time < 500ms": (r) => r.timings.duration < 500,
  });

  sleep(0.5);
}
