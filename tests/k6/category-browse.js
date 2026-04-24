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
  // List top-level categories
  const res = http.get(`${BASE_URL}/api/v1/categories`);

  check(res, {
    "status is 200": (r) => r.status === 200,
    "has categories": (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data && Array.isArray(body.data);
      } catch {
        return false;
      }
    },
    "response time < 300ms": (r) => r.timings.duration < 300,
  });

  // Pick random category and browse products
  try {
    const cats = JSON.parse(res.body).data;
    if (cats && cats.length > 0) {
      const cat = cats[Math.floor(Math.random() * cats.length)];
      const prodRes = http.get(
        `${BASE_URL}/api/v1/products?category_id=${cat.id}&limit=10`
      );
      check(prodRes, {
        "category products 200": (r) => r.status === 200,
      });
    }
  } catch {
    // ignore
  }

  sleep(0.5);
}
