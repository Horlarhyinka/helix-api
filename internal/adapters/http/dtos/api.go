package dtos

import "encoding/json"

type HttpResponse struct {
	Data       any    `json:"data"`
	Status     string `json:"status"`
	StatusCode int    `json:"status_code"`
	Metadata   string `json:"metadata"`
}

type HttpError struct {
	Status  string            `json:"status"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

type ApiResponse struct{}

func (r ApiResponse) ToHttpResponse(status int, metadata map[string]any) (HttpResponse, error) {
	res := HttpResponse{}
	if metadata != nil {
		mb, err := json.Marshal(metadata)
		if err != nil {
			return HttpResponse{}, err
		}
		res.Metadata = string(mb)
	}
	res.Data = r
	return res, nil
}

func (e HttpError) Error() string {
	return e.Message
}

const (
	HttpErrorCodeOk           = "OK"
	HttpErrorCodeClientError  = "INVALID_INPUT"
	HttpErrorCodeServerError  = "SERVER_ERROR"
	HttpErrorCodeUnknownError = "UNKNOWN_ERROR"
)

const (
	HttpStatusSuccess = "SUCCESS"
	HttpStatusError   = "ERROR"
)
