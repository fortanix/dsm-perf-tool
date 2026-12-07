package cmd

import (
	"encoding/json"
	"testing"

	"github.com/fortanix/sdkms-client-go/sdkms"
	"github.com/stretchr/testify/require"
)

func TestEncodeAPIKey(t *testing.T) {
	const expected = "YXBwLWlkOnRlc3Qtc2VjcmV0"
	app := &sdkms.App{AppID: "app-id"}

	for _, testCase := range []struct {
		name       string
		credential string
		wantError  bool
	}{
		{name: "single secret", credential: `{"secret":"test-secret"}`},
		{name: "combined credentials", credential: `{"all":[{"awsiam":{}},{"secret":"test-secret"}]}`},
		{name: "missing secret", credential: `{"awsiam":{}}`, wantError: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var response sdkms.AppCredentialResponse
			require.NoError(t, json.Unmarshal([]byte(`{"credential":`+testCase.credential+`}`), &response))

			apiKey, err := encodeAPIKey(app, &response)
			if testCase.wantError {
				require.ErrorContains(t, err, "has no secret credential")
				return
			}
			require.NoError(t, err)
			require.Equal(t, expected, apiKey)
		})
	}
}
