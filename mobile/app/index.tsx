import { Text, View } from "react-native";
import { usePushRegistration } from "@/hooks/usePushRegistration";

export default function Index() {
  const { url, error } = usePushRegistration();

  return (
    <View style={{ flex: 1, alignItems: "center", justifyContent: "center", padding: 24 }}>
      {error && <Text>{error}</Text>}
      {url && <Text selectable>{url}</Text>}
      {!url && !error && <Text>Setting up your ping URL...</Text>}
    </View>
  );
}
