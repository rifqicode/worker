import { apiRequest } from "@/lib/api/client";
import type { AuthPayload, LoginInput, User } from "@/types/auth";

export function login(input: LoginInput) {
  return apiRequest<AuthPayload>("/auth/login", {
    method: "POST",
    body: input,
    auth: false,
  });
}

export function me() {
  return apiRequest<User>("/auth/me");
}

export function logout() {
  return apiRequest<{ message: string }>("/auth/logout", {
    method: "POST",
  });
}
