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

// Get product IDs to fetch reviews for.
export function setup() {
  const res = http.get(`${BASE_URL}/api/v1/products?limit=20`);
  const products = JSON.parse(res.body).data?.products || [];
  const ids = products.map((p) => p.id);
  if (ids.length === 0) throw new Error("No products found");
  return { ids };
}

export default function (data) {
  const id = data.ids[Math.floor(Math.random() * data.ids.length)];
  const res = http.get(`${BASE_URL}/api/v1/products/${id}/reviews`);

  check(res, {
    "status is 200": (r) => r.status === 200,
    "has reviews data": (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data !== undefined;
      } catch {
        return false;
      }
    },
    "response time < 500ms": (r) => r.timings.duration < 500,
  });

  sleep(0.5);
}
