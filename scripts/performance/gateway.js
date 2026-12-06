import http from "k6/http";
import { check } from "k6";
import { Counter } from "k6/metrics";

const mode = __ENV.MODE || "proxy";
const baseURL = (__ENV.BASE_URL || "").replace(/\/$/, "");
const limitedBaseURL = (__ENV.LIMITED_BASE_URL || "").replace(/\/$/, "");
const upstreamURL = (__ENV.UPSTREAM_URL || "").replace(/\/$/, "");
const apiKeys = [__ENV.API_KEY_A, __ENV.API_KEY_B].filter(Boolean);
const unexpectedResponses = new Counter("unexpected_http_responses");
const expectedRateLimits = new Counter("expected_rate_limited_responses");

if (mode !== "direct" && apiKeys.length === 0) {
  throw new Error("API_KEY_A is required for gateway scenarios");
}
if (mode === "direct" && upstreamURL === "") {
  throw new Error("UPSTREAM_URL is required for the direct-upstream scenario");
}
if (mode === "rate-limit" && limitedBaseURL === "") {
  throw new Error("LIMITED_BASE_URL is required for the rate-limit scenario");
}

const rateLimitMode = mode === "rate-limit";
http.setResponseCallback(rateLimitMode ? http.expectedStatuses(200, 429) : http.expectedStatuses(200));

const profile = __ENV.PROFILE || "full";
const rampStages = profile === "smoke"
  ? [
      { duration: "2s", target: 5 },
      { duration: "2s", target: 10 },
      { duration: "2s", target: 0 },
    ]
  : [
      { duration: "10s", target: 10 },
      { duration: "10s", target: 25 },
      { duration: "10s", target: 50 },
      { duration: "10s", target: 50 },
      { duration: "10s", target: 0 },
    ];
const rampScenario = {
  executor: "ramping-vus",
  startVUs: 0,
  stages: rampStages,
  gracefulRampDown: "5s",
};

export const options = {
  scenarios: {
    workload: mode === "ramp"
      ? rampScenario
      : {
          executor: "constant-vus",
          vus: Number(__ENV.VUS || 10),
          duration: __ENV.DURATION || "30s",
        },
  },
  thresholds: {
    unexpected_http_responses: ["count==0"],
    checks: ["rate>0.99"],
    ...(rateLimitMode ? { expected_rate_limited_responses: ["count>0"] } : {}),
  },
};

export default function () {
  let url;
  let headers = {};

  if (mode === "direct") {
    url = `${upstreamURL}/echo`;
  } else {
    const keyIndex = mode === "multi-tenant" ? (__VU % apiKeys.length) : 0;
    headers = { "X-API-Key": apiKeys[keyIndex] };
    if (mode === "proxy" || mode === "ramp") {
      url = `${baseURL}/api/consumer/proxy/perf/echo`;
    } else if (mode === "rate-limit") {
      url = `${limitedBaseURL}/api/consumer/whoami`;
    } else {
      url = `${baseURL}/api/consumer/whoami`;
    }
  }

  const response = http.get(url, { headers, tags: { workload: mode } });
  const expected = rateLimitMode
    ? response.status === 200 || response.status === 429
    : response.status === 200;
  if (rateLimitMode && response.status === 429) {
    expectedRateLimits.add(1);
  }
  if (!expected) {
    unexpectedResponses.add(1);
  }
  check(response, {
    "response status is expected": () => expected,
  });
}
