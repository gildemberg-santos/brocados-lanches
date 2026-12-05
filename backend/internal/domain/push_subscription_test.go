package domain

import "testing"

func TestPushSubscriptionInputValidate(t *testing.T) {
	valid := PushSubscriptionInput{
		Endpoint: "https://push.example.test/sub/123",
		Keys:     PushSubscriptionKeys{P256DH: "p256dh-key", Auth: "auth-key"},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid input rejected: %v", err)
	}

	cases := []struct {
		name  string
		input PushSubscriptionInput
	}{
		{"missing endpoint", PushSubscriptionInput{Keys: valid.Keys}},
		{"invalid endpoint", PushSubscriptionInput{Endpoint: "not-a-url", Keys: valid.Keys}},
		{"missing p256dh", PushSubscriptionInput{Endpoint: valid.Endpoint, Keys: PushSubscriptionKeys{Auth: "a"}}},
		{"missing auth", PushSubscriptionInput{Endpoint: valid.Endpoint, Keys: PushSubscriptionKeys{P256DH: "p"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.input.Validate(); err == nil {
				t.Fatalf("expected validation error")
			}
		})
	}
}

func TestPushSubscriptionInputNormalize(t *testing.T) {
	got := PushSubscriptionInput{
		Endpoint: " https://push.example.test/sub ",
		Keys:     PushSubscriptionKeys{P256DH: " p ", Auth: " a "},
	}.Normalize()
	if got.Endpoint != "https://push.example.test/sub" || got.Keys.P256DH != "p" || got.Keys.Auth != "a" {
		t.Fatalf("unexpected normalized value: %+v", got)
	}
}
