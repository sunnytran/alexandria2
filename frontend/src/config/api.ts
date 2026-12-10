const apiBaseUrl = import.meta.env.VITE_API_BASE_URL;

function getApiBaseUrl(): URL {
  if (!apiBaseUrl?.trim()) {
    throw new Error(
      "VITE_API_BASE_URL is required to resolve API URLs. Configure it in the selected Vite mode.",
    );
  }

  let baseUrl: URL;
  try {
    baseUrl = new URL(apiBaseUrl);
  } catch {
    throw new Error("VITE_API_BASE_URL must be a valid absolute URL.");
  }

  if (baseUrl.protocol !== "http:" && baseUrl.protocol !== "https:") {
    throw new Error("VITE_API_BASE_URL must use the http or https protocol.");
  }

  return baseUrl;
}

/**
 * Resolve an API path against the configured API Gateway endpoint.
 *
 * The endpoint's path is treated as an API Gateway stage prefix, so a path
 * such as `/boards` does not discard a configured `/prod` or `/local` stage.
 */
export function apiUrl(path: string): string {
  const baseUrl = getApiBaseUrl();
  const trimmedPath = path.trim();

  if (!trimmedPath) {
    throw new Error("API paths must not be empty.");
  }

  if (/^(?:[a-z][a-z\d+.-]*:)?\/\//i.test(trimmedPath)) {
    throw new Error("API paths must be relative paths, not absolute URLs.");
  }

  const basePath = baseUrl.pathname.replace(/\/+$/, "");
  const requestPath = trimmedPath.replace(/^\/+/, "");
  const resolvedUrl = new URL(`${basePath}/${requestPath}`, baseUrl.origin);

  return resolvedUrl.toString();
}
