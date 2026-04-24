import http from "k6/http";
import { check, group, sleep } from "k6";
import { BASE_URL, TEST_EMAIL, TEST_PASSWORD, smokeOptions } from "./config.js";

// Checkout flow is a multi-step scenario — run as smoke test (low VUs)
// to validate the full path works under light load.
export const options = {
  ...smokeOptions,
  thresholds: {
    http_req_duration: ["p(95)<1000"],
    http_req_failed: ["rate<0.10"],
  },
};

const headers = (token) => ({
  "Content-Type": "application/json",
  Authorization: `Bearer ${token}`,
});

export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({
      email: TEST_EMAIL,
      password: TEST_PASSWORD,
    }),
    { headers: { "Content-Type": "application/json" } }
  );

  const body = JSON.parse(loginRes.body);
  const token = body.data?.tokens?.access_token;
  if (!token) {
    throw new Error("Failed to authenticate for checkout test");
  }
  return { token };
}

export default function (data) {
  const h = headers(data.token);

  // Step 1: List products to get a product ID + details.
  let product;
  group("1. Browse products", () => {
    const res = http.get(`${BASE_URL}/api/v1/products?limit=5`, { headers: h });
    check(res, { "products listed": (r) => r.status === 200 });

    try {
      const products = JSON.parse(res.body).data?.products;
      if (products && products.length > 0) {
        product = products[0];
      }
    } catch {
      // ignore
    }
  });

  if (!product) {
    console.warn("No products found, skipping checkout flow");
    return;
  }

  // Step 2: Add to cart with all required fields.
  group("2. Add to cart", () => {
    const res = http.post(
      `${BASE_URL}/api/v1/cart/items`,
      JSON.stringify({
        product_id: product.id,
        vendor_id: product.vendor_id,
        quantity: 1,
        price: product.price,
        product_name: product.name,
      }),
      { headers: h }
    );
    check(res, { "item added to cart": (r) => r.status === 200 || r.status === 201 });
  });

  // Step 3: Get shipping options.
  group("3. Get shipping options", () => {
    const res = http.post(
      `${BASE_URL}/api/v1/shipping/calculate`,
      JSON.stringify({
        origin: { cityId: "152", district: "", postalCode: "" },
        destination: { cityId: "444", district: "", postalCode: "" },
        items: [{ weight: 1000, length: 20, width: 15, height: 10 }],
        itemValue: 500000,
      }),
      { headers: h }
    );
    check(res, { "shipping calculated": (r) => r.status === 200 });
  });

  // Step 4: View cart and get cart ID.
  let cartId;
  group("4. View cart", () => {
    const res = http.get(`${BASE_URL}/api/v1/cart`, { headers: h });
    check(res, { "cart retrieved": (r) => r.status === 200 });

    try {
      cartId = JSON.parse(res.body).data?.id;
    } catch {
      // ignore
    }
  });

  // Step 5: Checkout.
  if (cartId) {
    group("5. Checkout", () => {
      const res = http.post(
        `${BASE_URL}/api/v1/checkout`,
        JSON.stringify({ cart_id: cartId }),
        { headers: h }
      );
      check(res, { "checkout created": (r) => r.status === 200 || r.status === 201 });
    });
  }

  sleep(1);
}
