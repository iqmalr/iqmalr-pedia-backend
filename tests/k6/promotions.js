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

export default function () {
  // List active promotions (public)
  const promoRes = http.get(`${BASE_URL}/api/v1/promotions?is_active=true`);
  check(promoRes, {
    "promotions 200": (r) => r.status === 200,
    "has promotions": (r) => {
      try {
        return JSON.parse(r.body).data !== undefined;
      } catch {
        return false;
      }
    },
  });

  // List banners (public)
  const bannerRes = http.get(`${BASE_URL}/api/v1/banners?is_active=true`);
  check(bannerRes, {
    "banners 200": (r) => r.status === 200,
    "has banners": (r) => {
      try {
        return JSON.parse(r.body).data !== undefined;
      } catch {
        return false;
      }
    },
  });

  // List vouchers (public)
  const voucherRes = http.get(`${BASE_URL}/api/v1/vouchers`);
  check(voucherRes, {
    "vouchers 200": (r) => r.status === 200,
  });

  sleep(0.5);
}
