import type { Env } from "./types";

const TOKEN_PATTERN = /^[a-fA-F0-9]{32}$/;

function constantTimeEqual(left: string, right: string): boolean {
  if (left.length !== right.length) {
    return false;
  }

  let difference = 0;
  for (let index = 0; index < left.length; index += 1) {
    difference |= left.charCodeAt(index) ^ right.charCodeAt(index);
  }
  return difference === 0;
}

export function isAuthorized(request: Request, env: Env): boolean {
  const expected = env.APP_AUTH_TOKEN;
  if (!TOKEN_PATTERN.test(expected)) {
    return false;
  }

  const authorization = request.headers.get("Authorization") ?? "";
  const prefix = "Bearer ";
  if (!authorization.startsWith(prefix)) {
    return false;
  }

  return constantTimeEqual(authorization.slice(prefix.length), expected);
}
