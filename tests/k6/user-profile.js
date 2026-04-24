import http from "k6/http";
import { check, sleep } from "k6";
import { BASE_URL, TEST_EMAIL, TEST_PASSWORD, loadOptions } from "./config.js";

export const options = {
  ...loadOptions,
  thresholds: {
    http_req_duration: ["p(95)<300"],
    http_req_failed: ["rate<0.05"],
  },
};

export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({ email: TEST_EMAIL, password: TEST_PASSWORD }),
    { headers: { "Content-Type": "application/json" } }
  );
  const token = JSON.parse(loginRes.body).data?.tokens?.access_token;
  if (!token) throw new Error("Failed to authenticate");
  return { token };
}

export default function (data) {
  const res = http.get(`${BASE_URL}/api/v1/users/me`, {
    headers: { Authorization: `Bearer ${data.token}` },
  });

  check(res, {
    "status is 200": (r) => r.status === 200,
    "has user data": (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data && body.data.email;
      } catch {
        return false;
      }
    },
    "response time < 300ms": (r) => r.timings.duration < 300,
  });

  sleep(0.5);
}
