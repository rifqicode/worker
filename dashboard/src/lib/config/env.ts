const apiBaseUrl = import.meta.env.VITE_API_BASE_URL;

if (!apiBaseUrl) {
  // Keep this warning visible in browser console for misconfigured environments.
  // App still runs so users can fix it from Settings page guidance.
  console.warn("VITE_API_BASE_URL is not set. API calls will fail.");
}

export const env = {
  apiBaseUrl: apiBaseUrl ?? "",
};
