export async function onRequest({ request, env }) {
  const incoming = new URL(request.url);
  if (incoming.origin !== env.PUBLIC_ORIGIN) {
    return new Response("Unknown frontend origin", { status: 404 });
  }

  let target;
  try {
    target = new URL(env.API_ORIGIN);
    if (target.protocol !== "https:" || target.href !== target.origin + "/") {
      throw new Error("Expected an HTTPS origin");
    }
  } catch {
    return new Response("API origin is unavailable", { status: 503 });
  }

  // Keep the configured upstream even when a request path begins with //.
  target.pathname = incoming.pathname;
  target.search = incoming.search;
  // Return redirects to the browser so OAuth and session cookies stay intact.
  const upstream = await fetch(new Request(target, request), { redirect: "manual" });
  const response = new Response(upstream.body, upstream);
  response.headers.set("Cache-Control", "no-store");
  return response;
}
