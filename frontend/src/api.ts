import axios from "axios";

export const api = axios.create({
  baseURL: "/api",
});
export type User = {
  name: string;
  email: string;
  created_at: string;
};
export type Share = { token: string; expires_at: string };
export type Item = {
  id: number;
  original_name: string;
  size: number;
  created_at: string;
  download_count: number;
  link: Share | null;
};
export function error(e: unknown) {
  if (axios.isAxiosError(e))
    return (
      e.response?.data?.error ||
      (e.response?.status === 404
        ? "File or link unavailable"
        : "Request failed. Please try again.")
    );
  return e instanceof Error ? e.message : "Something went wrong";
}
export function size(n: number) {
  return n < 1024
    ? n + " B"
    : n < 1048576
      ? (n / 1024).toFixed(1) + " KB"
      : (n / 1048576).toFixed(1) + " MB";
}
export function date(s: string) {
  return new Date(s).toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
    year: "numeric",
  });
}
export async function download(url: string, name: string) {
  const { data } = await api.get(url + "/download", { responseType: "blob" });
  const a = document.createElement("a");
  a.href = URL.createObjectURL(data);
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 30000);
}
