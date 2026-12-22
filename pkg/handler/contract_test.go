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
	"strings"
	"testing"

	damagerequest "github.com/AnNoName1/warhammer40k10thCalc/pkg/models"
	"github.com/go-openapi/spec"
	"github.com/santhosh-tekuri/jsonschema/v6"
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
	const path = "/damage/calculate"
	if err = spec.ExpandSpec(&api, nil); err != nil {
		t.Fatal(err)
	}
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
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft4)
	const url = "https://test.invalid/swagger.json"
	if err := c.AddResource(url, doc); err != nil {
		t.Fatal(err)
	}
	response, err := c.Compile(url + "#/paths/~1damage~1calculate/post/responses/200/schema")
	if err != nil {
		t.Fatal(err)
	}
	actual, err := jsonschema.UnmarshalJSON(rr.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err := response.Validate(actual); err != nil {
		t.Fatalf("response violates published schema: %v", err)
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

func TestInvalidDamagePayloads(t *testing.T) {
	valid := validRequestJSON()
	for name, body := range map[string]string{
		"null boolean":    strings.Replace(valid, `"ap": 0`, `"blast": null`, 1),
		"second document": valid + "{}",
		"missing dice":    strings.Replace(valid, `"attacks_string": "1",`, "", 1),
	} {
		t.Run(name, func(t *testing.T) {
			mock := &MockCalculator{}
			rr := httptest.NewRecorder()
			CalculateDamageHandler(mock, zap.NewNop()).ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/damage/calculate", strings.NewReader(body)))
			if rr.Code != http.StatusBadRequest || mock.Called {
				t.Errorf("status=%d called=%t, want 400 before calculation", rr.Code, mock.Called)
			}
		})
	}
}

func TestInvalidDamageResponse(t *testing.T) {
	rr := httptest.NewRecorder()
	CalculateDamageHandler(&MockCalculator{OmitDamage: true}, zap.NewNop()).ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/damage/calculate", strings.NewReader(validRequestJSON())))
	var failure APIError
	if err := json.Unmarshal(rr.Body.Bytes(), &failure); err != nil || rr.Code != http.StatusInternalServerError || failure.Message == "" {
		t.Fatalf("want 500 with JSON error, got %d %s (decode error %v)", rr.Code, rr.Body, err)
	}
}

func TestDirectDTOValidation(t *testing.T) {
	var dto damagerequest.DamageRequestDTO
	if err := json.Unmarshal([]byte(validRequestJSON()), &dto); err != nil {
		t.Fatal(err)
	}
	if err := dto.Validate(); err != nil {
		t.Fatalf("valid DTO: %v", err)
	}
	dto.Target.Save = 1
	if err := dto.Validate(); err == nil {
		t.Error("accepted save=1, want schema error")
	}
}

func TestDamageRequestUsesExactPropertyNames(t *testing.T) {
	body := strings.Replace(validRequestJSON(), `"num_models": 1`, `"num_models": 1, "NUM_MODELS": 0`, 1)
	dto, err := damagerequest.DecodeDamageRequest(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if dto.Attacker.NumModels != 1 {
		t.Errorf("num_models=%d, want 1 despite unrelated NUM_MODELS", dto.Attacker.NumModels)
	}
}
