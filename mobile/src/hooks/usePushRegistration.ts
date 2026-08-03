import { useEffect, useState } from "react";
import * as Notifications from "expo-notifications";
import { registerDevice } from "@/api/client";

// Requests notification permissions, grabs the device's Expo push token,
// and registers it with the backend to get back a unique ping URL.
export function usePushRegistration() {
  const [url, setUrl] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    (async () => {
      try {
        const { status } = await Notifications.requestPermissionsAsync();
        if (status !== "granted") {
          setError("Notification permission not granted");
          return;
        }

        const { data: expoPushToken } = await Notifications.getExpoPushTokenAsync();
        const { url } = await registerDevice(expoPushToken);
        setUrl(url);
      } catch (e) {
        setError(e instanceof Error ? e.message : "Unknown error");
      }
    })();
  }, []);

  return { url, error };
}
