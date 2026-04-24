import http from "k6/http";
import { check, sleep } from "k6";
import { BASE_URL, TEST_EMAIL, TEST_PASSWORD, loadOptions } from "./config.js";

export const options = {
  ...loadOptions,
  thresholds: {
    http_req_duration: ["p(95)<200"],
    http_req_failed: ["rate<0.05"],
  },
};

const TEST_USER = {
  email: TEST_EMAIL,
  password: TEST_PASSWORD,
};

export default function () {
  const res = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify(TEST_USER),
    { headers: { "Content-Type": "application/json" } }
  );

  check(res, {
    "status is 200": (r) => r.status === 200,
    "has access token": (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data && body.data.tokens && body.data.tokens.access_token;
      } catch {
        return false;
      }
    },
    "response time < 200ms": (r) => r.timings.duration < 200,
  });

  sleep(0.5);
}
