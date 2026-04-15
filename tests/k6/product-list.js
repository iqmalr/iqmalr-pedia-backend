import http from "k6/http";
import { check, sleep } from "k6";
import { BASE_URL, loadOptions } from "./config.js";

export const options = {
  ...loadOptions,
  thresholds: {
    http_req_duration: ["p(95)<300"],
    http_req_failed: ["rate<0.05"],
  },
};

export default function () {
  // Public endpoint — no auth needed.
  const page = Math.floor(Math.random() * 5) + 1;
  const res = http.get(`${BASE_URL}/api/v1/products?page=${page}&limit=20`);

  check(res, {
    "status is 200": (r) => r.status === 200,
    "has products array": (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data && Array.isArray(body.data.products);
      } catch {
        return false;
      }
    },
    "response time < 300ms": (r) => r.timings.duration < 300,
  });

  sleep(0.5);
}
