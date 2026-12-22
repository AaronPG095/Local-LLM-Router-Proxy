package proxy

import (
	"io"
	"net/http"
)

func readOpenAINonStreamingResponse(w http.ResponseWriter, resp *http.Response, isStream bool) ([]byte, error) {
	if isStream {
		return nil, nil
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		resp.StatusCode = http.StatusBadGateway
		writeJSONError(w, http.StatusBadGateway, "upstream response read failed")
	}
	return body, err
}
