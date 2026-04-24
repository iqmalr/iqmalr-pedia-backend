// Shared config for all k6 test scripts.

export const BASE_URL = __ENV.BASE_URL || "http://localhost:8000";

// Default test credentials (must match seed data).
export const TEST_EMAIL = __ENV.TEST_EMAIL || "customer.001@example.com";
export const TEST_PASSWORD = __ENV.TEST_PASSWORD || "password123";

// Default thresholds applied to all tests.
export const defaultThresholds = {
  http_req_duration: ["p(95)<500"],
  http_req_failed: ["rate<0.05"],
};

// Smoke test: low load, verify correctness.
export const smokeOptions = {
  vus: 1,
  duration: "10s",
  thresholds: defaultThresholds,
};

// Load test: moderate sustained load.
export const loadOptions = {
  stages: [
    { duration: "30s", target: 10 },
    { duration: "1m", target: 10 },
    { duration: "10s", target: 0 },
  ],
  thresholds: defaultThresholds,
};

// Stress test: find breaking point.
export const stressOptions = {
  stages: [
    { duration: "30s", target: 20 },
    { duration: "1m", target: 50 },
    { duration: "30s", target: 100 },
    { duration: "10s", target: 0 },
  ],
  thresholds: {
    http_req_duration: ["p(95)<1000"],
    http_req_failed: ["rate<0.10"],
  },
};
