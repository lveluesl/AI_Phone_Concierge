import axios, { AxiosError } from 'axios';

/**
 * Extends the Axios InternalAxiosRequestConfig to include a retry flag.
 */
declare module 'axios' {
  export interface InternalAxiosRequestConfig {
    _retry?: boolean;
  }
}

/**
 * Base URL for API requests, taken from environment variables or defaulting to "http://localhost:27284".
 * The backend server runs on port 27284 and serves RPC at /rpc
 */
const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:27284';

/**
 * Creates an Axios instance configured with the base API URL.
 */
const axiosInstance = axios.create({
  baseURL: API_URL,
});

// Initialize Authorization header from localStorage if token exists
const authToken = localStorage.getItem('authToken');
if (authToken) {
  axiosInstance.defaults.headers.common[
    'Authorization'
  ] = `Bearer ${authToken}`;
}

/**
 * Interceptor to handle request configuration before the request is sent.
 * Removes "undefined" from the start of URLs if present.
 * Also adds Authorization header if token exists in localStorage.
 */
axiosInstance.interceptors.request.use(
  (config) => {
    if (config.url?.startsWith('undefined')) {
      config.url = config.url.replace('undefined', '');
    }
    // Add Authorization header if token exists
    const token = localStorage.getItem('authToken');
    if (token && !config.headers.Authorization) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

/**
 * Sets up interceptors for handling token refresh logic when receiving a 401 error.
 * Attaches the refreshed token to the failed request and retries it.
 * Also handles 403 Forbidden errors by logging the user out and setting repository access to false.
 */
const setupAxiosInterceptors = (
  refreshAccessToken: () => Promise<{ token: string; refresh_token: string }>,
  logout: () => void,
  setHasRepoAccess: (value: boolean) => void
) => {
  axiosInstance.interceptors.response.use(
    (response) => response,
    async (error: AxiosError) => {
      const originalRequest = error.config;

      if (
        error.response?.status === 401 &&
        originalRequest &&
        !originalRequest._retry
      ) {
        originalRequest._retry = true;

        try {
          const { token, refresh_token } = await refreshAccessToken();
          localStorage.setItem('authToken', token);
          localStorage.setItem('refreshToken', refresh_token);
          axiosInstance.defaults.headers.common[
            'Authorization'
          ] = `Bearer ${token}`;

          // Retry the original request with the new token
          return axiosInstance(originalRequest);
        } catch (refreshError) {
          logout();
          return Promise.reject(refreshError);
        }
      }

      if (error.response?.status === 403) {
        setHasRepoAccess(false);
        logout();
        return Promise.reject(error);
      }

      return Promise.reject(error);
    }
  );
};

export default axiosInstance;
export { setupAxiosInterceptors };

export const checkAppStatus = async () => {
  try {
    const response = await axiosInstance.get('/app-status');
    return response.data;
  } catch (error) {
    if (axios.isAxiosError(error) && error.response) {
      //TODO: Handle error
    }
    return { githubIntegrationEnabled: false };
  }
};
