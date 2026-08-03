package notification

// Notifier sends a push notification to a device.
type Notifier interface {
	Send(expoPushToken, title, body string) error
}

// ExpoClient sends notifications via Expo's push API.
// See: https://docs.expo.dev/push-notifications/sending-notifications/
type ExpoClient struct {
	accessToken string
}

func NewExpoClient(accessToken string) *ExpoClient {
	return &ExpoClient{accessToken: accessToken}
}

// TODO: POST to https://exp.host/--/api/v2/push/send with the message
// payload and accessToken, and handle Expo's per-ticket error responses.
func (c *ExpoClient) Send(expoPushToken, title, body string) error {
	return nil
}
