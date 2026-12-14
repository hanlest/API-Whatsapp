package storage

import (
	"errors"
	"net/http"
	"strings"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
)

var errMiniCloudAPIKeyMissing = errors.New("MINICLOUD_API_KEY must be set when media storage driver is minicloud")

// miniCloudAPIKeyHeader is the header expected by API-MiniCloud (service/admin keys).
const miniCloudAPIKeyHeader = "X-Api-Key"

func applyMiniCloudAuth(req *http.Request) {
	if req == nil {
		return
	}
	if key := strings.TrimSpace(config.MiniCloudAPIKey); key != "" {
		req.Header.Set(miniCloudAPIKeyHeader, key)
	}
}

func miniCloudAPIKeyRequired() error {
	if strings.TrimSpace(config.MiniCloudAPIKey) == "" {
		return errMiniCloudAPIKeyMissing
	}
	return nil
}