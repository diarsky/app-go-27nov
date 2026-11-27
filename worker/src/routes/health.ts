export function health(): Response {
  return Response.json(
    { status: "ok", service: "app-go-27nov-gateway" },
    {
      headers: {
        "Cache-Control": "no-store",
      },
    },
  );
}
