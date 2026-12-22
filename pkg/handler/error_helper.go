// Copyright (c) 2025 Olbutov Aleksandr
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package handler

import (
	"net/http"

	damagerequest "github.com/AnNoName1/warhammer40k10thCalc/pkg/models"
)

// APIError defines a standardized JSON error response.
type APIError struct {
	Message     string `json:"message" validate:"required"`
	RequestUUID string `json:"request_uuid" validate:"required"`
}

// SendError writes an APIError as the JSON response body, setting the
// Content-Type header and status code. reqID may be empty if none was
// resolved for the request.
func SendError(w http.ResponseWriter, reqID string, message string, code int) {
	if err := writePayload(w, code, APIError{Message: message, RequestUUID: reqID}); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func writePayload(w http.ResponseWriter, status int, value any) error {
	raw, err := damagerequest.MarshalDamageResponse(status, value)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(raw, '\n'))
	return nil
}
