import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

// tokenStore keeps a module-level cache, so each test loads a fresh copy.
async function loadStore() {
  vi.resetModules();
  return import("./tokenStore");
}

beforeEach(() => sessionStorage.clear());
afterEach(() => vi.restoreAllMocks());

describe("tokenStore", () => {
  test("starts with no token", async () => {
    const { getToken } = await loadStore();
    expect(getToken()).toBeNull();
  });

  test("setToken saves to memory and sessionStorage", async () => {
    const { getToken, setToken } = await loadStore();
    setToken("abc");
    expect(getToken()).toBe("abc");
    expect(sessionStorage.getItem("eatme_token")).toBe("abc");
  });

  test("picks the token back up from sessionStorage after a page refresh", async () => {
    sessionStorage.setItem("eatme_token", "saved");
    const { getToken } = await loadStore();
    expect(getToken()).toBe("saved");
  });

  test("clearToken removes it from both places", async () => {
    const { getToken, setToken, clearToken } = await loadStore();
    setToken("abc");
    clearToken();
    expect(getToken()).toBeNull();
    expect(sessionStorage.getItem("eatme_token")).toBeNull();
  });

  test("still works in memory when sessionStorage is blocked", async () => {
    const blocked = () => {
      throw new Error("SecurityError");
    };
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(blocked);
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(blocked);
    vi.spyOn(Storage.prototype, "removeItem").mockImplementation(blocked);

    const { getToken, setToken, clearToken } = await loadStore();
    expect(getToken()).toBeNull();
    setToken("abc");
    expect(getToken()).toBe("abc");
    clearToken();
    expect(getToken()).toBeNull();
  });
});
