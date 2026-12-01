import { renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, test, vi } from "vitest";
import { AuthContext, type AuthValue } from "../features/auth/authContext";
import { useAuth } from "./useAuth";

describe("useAuth", () => {
  test("returns the value from AuthProvider", () => {
    const value: AuthValue = {
      user: { username: "ava", user_id: 1 },
      loading: false,
      login: vi.fn(),
      logout: vi.fn(),
    };
    const wrapper = ({ children }: { children: ReactNode }) => (
      <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
    );

    const { result } = renderHook(() => useAuth(), { wrapper });

    expect(result.current).toBe(value);
  });

  test("throws a clear error when used outside AuthProvider", () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    expect(() => renderHook(() => useAuth())).toThrow("useAuth must be used inside <AuthProvider>");
  });
});
