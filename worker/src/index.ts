import { isAuthorized } from "./auth";
import { health } from "./routes/health";
import type { Env } from "./types";

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    if (url.pathname !== "/api/health") {
      return Response.json({ error: "not_found" }, { status: 404 });
    }
    if (request.method !== "GET") {
      return Response.json(
        { error: "method_not_allowed" },
        { status: 405, headers: { Allow: "GET" } },
      );
    }
    if (!isAuthorized(request, env)) {
      return Response.json(
        { error: "unauthorized" },
        {
          status: 401,
          headers: {
            "Cache-Control": "no-store",
            "WWW-Authenticate": "Bearer",
          },
        },
      );
    }
    return health();
  },
};
