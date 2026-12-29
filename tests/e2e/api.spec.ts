import { expect, test } from "@playwright/test";
import { authorizationOf } from "./opencloud";

// .env makes the group "programmers" of the demo users the one that may use the devices

test("a member of the group gets the devices with their rooms", async ({
  browser,
  request,
}) => {
  const authorization = await authorizationOf(browser, "alan");

  const response = await request.get("/api/cast/targets", {
    headers: { authorization },
  });

  expect(response.status()).toBe(200);
  expect(await response.json()).toEqual({
    targets: [
      {
        id: "mpd-home",
        name: "Home",
        type: "mpd",
        kinds: ["audio"],
        available: true,
        rooms: [
          expect.objectContaining({ name: "Kitchen" }),
          expect.objectContaining({ name: "Living room" }),
          expect.objectContaining({ name: "Bath" }),
        ],
      },
    ],
  });
});

test("other users are turned away", async ({ browser, request }) => {
  const authorization = await authorizationOf(browser, "mary");

  const response = await request.get("/api/cast/targets", {
    headers: { authorization },
  });

  expect(response.status()).toBe(403);
  expect(await response.json()).toEqual({ error: expect.any(String) });
});

test("nothing answers without an access token of OpenCloud", async ({
  request,
}) => {
  for (const headers of [
    {} as Record<string, string>,
    { authorization: "Bearer nonsense" },
    { authorization: "Basic YWxhbjpkZW1v" },
  ]) {
    const response = await request.get("/api/cast/targets", { headers });

    expect(response.status(), JSON.stringify(headers)).toBe(401);
  }
});

test("answers cannot run as a page of OpenCloud Web", async ({ request }) => {
  const response = await request.get("/api/cast/nonsense");

  expect(response.headers()).toMatchObject({
    "content-security-policy":
      "sandbox; default-src 'none'; frame-ancestors 'none'",
    "x-content-type-options": "nosniff",
  });
});
