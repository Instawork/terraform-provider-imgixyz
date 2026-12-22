package internal

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/jsonapi"
)

func marshalSourceUpdate(t *testing.T, currentKey, nextKey, secret string) string {
	t.Helper()
	next := &ImgixSource{
		ID:   "src",
		Name: "instawork-staging2-profile",
		Deployment: ImgixSourceDeployment{
			Type:        "s3",
			S3AccessKey: nextKey,
			S3SecretKey: secret,
			S3Bucket:    "bucket",
		},
	}
	var current *ImgixSource
	if currentKey != "" {
		current = &ImgixSource{ID: "src", Deployment: ImgixSourceDeployment{S3AccessKey: currentKey}}
	}
	prepareSourceUpdate(current, next)
	payload, err := jsonapi.Marshal(next)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestUpdateOmitsSecretWhenAccessKeyUnchanged(t *testing.T) {
	body := marshalSourceUpdate(t, "AKIA_CURRENT", "AKIA_CURRENT", "inactive-secret")
	if strings.Contains(body, "s3_secret_key") || strings.Contains(body, "inactive-secret") {
		t.Fatalf("unchanged access key must omit secret, body=%s", body)
	}
	if !strings.Contains(body, "AKIA_CURRENT") {
		t.Fatalf("access key missing from update, body=%s", body)
	}
}

func TestUpdateSendsSecretWhenAccessKeyChanges(t *testing.T) {
	body := marshalSourceUpdate(t, "AKIA_OLD", "AKIA_NEW", "new-secret")
	if !strings.Contains(body, "s3_secret_key") || !strings.Contains(body, "new-secret") {
		t.Fatalf("changed access key must send secret, body=%s", body)
	}
}

func TestUpdateOmitsPlaceholderSecret(t *testing.T) {
	body := marshalSourceUpdate(t, "AKIA_OLD", "AKIA_NEW", SECRET_KEY_PLACEHOLDER)
	if strings.Contains(body, "s3_secret_key") || strings.Contains(body, SECRET_KEY_PLACEHOLDER) {
		t.Fatalf("placeholder secret must be omitted, body=%s", body)
	}
}
