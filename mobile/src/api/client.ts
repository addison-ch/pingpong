import { API_BASE_URL } from "@/config";

export async function registerDevice(expoPushToken: string): Promise<{ url: string }> {
  const res = await fetch(`${API_BASE_URL}/api/register`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ expoPushToken }),
  });

  if (!res.ok) {
    throw new Error(`register failed: ${res.status}`);
  }

  return res.json();
}
