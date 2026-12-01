import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { ApiError, createAccount, getMe, login, request } from "./client";
import { getToken } from "./tokenStore";

vi.mock("./tokenStore", () => ({ getToken: vi.fn() }));

const fetchMock = vi.fn();

function respond(status: number, body: string) {
  fetchMock.mockResolvedValue(new Response(body, { status }));
}

beforeEach(() => {
  vi.stubGlobal("fetch", fetchMock);
  vi.mocked(getToken).mockReturnValue(null);
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.resetAllMocks();
});

describe("request", () => {
  test("sends a GET with JSON headers and returns the parsed body", async () => {
    respond(200, '{"ok":true}');

    await expect(request("/api/x")).resolves.toEqual({ ok: true });
    expect(fetchMock).toHaveBeenCalledExactlyOnceWith("/api/x", {
      method: "GET",
      headers: { "Content-Type": "application/json" },
      body: undefined,
    });
  });

  test("adds the bearer token when logged in", async () => {
    vi.mocked(getToken).mockReturnValue("tok");
    respond(200, "{}");

    await request("/api/x");

    expect(fetchMock.mock.calls[0][1].headers.Authorization).toBe("Bearer tok");
  });

  test("leaves the token off when auth is false", async () => {
    vi.mocked(getToken).mockReturnValue("tok");
    respond(200, "{}");

    await request("/api/x", { auth: false });

    expect(fetchMock.mock.calls[0][1].headers.Authorization).toBeUndefined();
  });

  test("JSON-encodes the body", async () => {
    respond(200, "{}");

    await request("/api/x", { method: "POST", body: { a: 1 } });

    expect(fetchMock.mock.calls[0][1]).toMatchObject({ method: "POST", body: '{"a":1}' });
  });

  test("returns null for an empty response", async () => {
    respond(200, "");
    await expect(request("/api/x")).resolves.toBeNull();
  });

  test.each([
    ["the error field", '{"error":"bad email"}', "bad email"],
    ["the message field", '{"message":"nope"}', "nope"],
    ["plain text", "invalid request body\n", "invalid request body\n"],
    ["a generic message when the body is empty", "", "Request failed (503)"],
  ])("throws ApiError using %s", async (_label, body, message) => {
    respond(503, body);

    const err = await request("/api/x").catch((e) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 503, message });
  });
});

describe("login", () => {
  test("posts credentials without a token and returns the token", async () => {
    vi.mocked(getToken).mockReturnValue("old");
    respond(200, '{"token":"new"}');

    await expect(login("a@b.c", "pw")).resolves.toBe("new");
    const [path, init] = fetchMock.mock.calls[0];
    expect(path).toBe("/api/login");
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body)).toEqual({ email: "a@b.c", password: "pw" });
    expect(init.headers.Authorization).toBeUndefined();
  });

  test.each(["jwt", "access_token"])("accepts the token under %s", async (field) => {
    respond(200, JSON.stringify({ [field]: "t" }));
    await expect(login("a@b.c", "pw")).resolves.toBe("t");
  });

  test("fails when the response has no token", async () => {
    respond(200, "{}");
    await expect(login("a@b.c", "pw")).rejects.toMatchObject({
      status: 500,
      message: "Login succeeded but no token came back",
    });
  });

  test("passes through a wrong-password error", async () => {
    respond(401, "invalid credentials");
    await expect(login("a@b.c", "bad")).rejects.toMatchObject({ status: 401 });
  });
});

describe("account endpoints", () => {
  test("createAccount posts to /api/create without a token", async () => {
    vi.mocked(getToken).mockReturnValue("tok");
    respond(200, '{"id":9}');
    const input = {
      first_name: "Ava",
      last_name: "Lee",
      email: "a@b.c",
      password: "pw",
      date_of_birth: "2000-01-01",
      gender: "Female" as const,
    };

    await expect(createAccount(input)).resolves.toEqual({ id: 9 });
    const [path, init] = fetchMock.mock.calls[0];
    expect(path).toBe("/api/create");
    expect(JSON.parse(init.body)).toEqual(input);
    expect(init.headers.Authorization).toBeUndefined();
  });

  test("getMe calls /api/me with the token", async () => {
    vi.mocked(getToken).mockReturnValue("tok");
    respond(200, '{"username":"ava","user_id":1}');

    await expect(getMe()).resolves.toEqual({ username: "ava", user_id: 1 });
    const [path, init] = fetchMock.mock.calls[0];
    expect(path).toBe("/api/me");
    expect(init.headers.Authorization).toBe("Bearer tok");
  });
});
