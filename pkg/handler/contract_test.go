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
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-openapi/spec"
	"go.uber.org/zap"

	"github.com/AnNoName1/warhammer40k10thCalc/internal/calculator"
)

func TestSwaggerDamageExample(t *testing.T) {
	data, err := os.ReadFile("../../docs/swagger.json")
	if err != nil {
		t.Fatal(err)
	}
	var api spec.Swagger
	if err = json.Unmarshal(data, &api); err != nil {
		t.Fatal(err)
	}
	if err = spec.ExpandSpec(&api, nil); err != nil {
		t.Fatal(err)
	}
	const path = "/damage/calculate"
	post := api.Paths.Paths[path].Post
	if post == nil {
		t.Fatal("missing damage POST")
	}
	var body map[string]any
	for _, param := range post.Parameters {
		if param.In == "body" && param.Schema != nil {
			body = exampleObject(*param.Schema)
		}
	}
	if len(body) == 0 {
		t.Fatal("missing Swagger request examples")
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, api.BasePath+path, bytes.NewReader(raw))
	rr := httptest.NewRecorder()
	CalculateDamageHandler(&calculator.DamageCalculatorImpl{}, zap.NewNop()).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("Swagger request %s returned %d: %s", raw, rr.Code, rr.Body)
	}
}

func exampleObject(schema spec.Schema) map[string]any {
	object := map[string]any{}
	for key, prop := range schema.Properties {
		switch {
		case prop.Example != nil:
			object[key] = prop.Example
		case len(prop.Enum) > 0:
			object[key] = prop.Enum[0]
		case len(prop.Properties) > 0:
			object[key] = exampleObject(prop)
		}
	}
	return object
}
