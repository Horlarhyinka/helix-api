package repositories

import (
	"encoding/base64"
	"encoding/json"
)

type Cursor struct {
}

func (c Cursor) Encode() string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

func Decode[D any](token string, cursorType D) (*D, error) {
	if token == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, err
	}
	var c D
	return &c, json.Unmarshal(b, &c)
}
