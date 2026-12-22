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

package damagerequest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/go-openapi/spec"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/AnNoName1/warhammer40k10thCalc/docs"
)

type damageContract struct {
	request   *jsonschema.Schema
	responses map[int]*jsonschema.Schema
}

var contract = compileDamageContract()

func compileDamageContract() damageContract {
	const source = "https://contract.invalid/swagger.json"
	raw := docs.SwaggerInfo.ReadDoc()
	var api spec.Swagger
	if err := json.Unmarshal([]byte(raw), &api); err != nil {
		panic(err)
	}
	const endpoint = "/damage/calculate"
	operation := api.Paths.Paths[endpoint].Post
	if operation == nil || operation.Responses == nil {
		panic("missing damage POST contract")
	}
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(raw))
	if err != nil {
		panic(err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft4)
	if err := compiler.AddResource(source, doc); err != nil {
		panic(err)
	}
	path := source + "#/paths/" + strings.ReplaceAll(endpoint, "/", "~1") + "/post"
	c := damageContract{responses: make(map[int]*jsonschema.Schema)}
	for i, p := range operation.Parameters {
		if p.In == "body" {
			c.request = compiler.MustCompile(fmt.Sprintf("%s/parameters/%d/schema", path, i))
		}
	}
	if c.request == nil {
		panic("missing damage request schema")
	}
	for status := range operation.Responses.StatusCodeResponses {
		c.responses[status] = compiler.MustCompile(fmt.Sprintf("%s/responses/%d/schema", path, status))
	}
	return c
}

func validatePayload(schema *jsonschema.Schema, raw []byte) error {
	if schema == nil {
		return fmt.Errorf("missing payload schema")
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	return schema.Validate(value)
}

func keepDeclaredProperties(schema *jsonschema.Schema, value any) {
	if schema.Ref != nil {
		schema = schema.Ref
	}
	object, ok := value.(map[string]any)
	if !ok || len(schema.Properties) == 0 {
		return
	}
	for key, child := range object {
		prop, declared := schema.Properties[key]
		if !declared {
			delete(object, key)
			continue
		}
		keepDeclaredProperties(prop, child)
	}
}

func DecodeDamageRequest(body io.Reader) (DamageRequestDTO, error) {
	value, err := jsonschema.UnmarshalJSON(body)
	if err != nil {
		return DamageRequestDTO{}, err
	}
	if err = contract.request.Validate(value); err != nil {
		return DamageRequestDTO{}, err
	}
	// encoding/json folds case when matching fields, but Swagger property names are case-sensitive.
	keepDeclaredProperties(contract.request, value)
	raw, err := json.Marshal(value)
	if err != nil {
		return DamageRequestDTO{}, err
	}
	var dto DamageRequestDTO
	if err := json.Unmarshal(raw, &dto); err != nil {
		return DamageRequestDTO{}, err
	}
	return dto, dto.validateRules()
}

func MarshalDamageResponse(status int, value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if err = validatePayload(contract.responses[status], raw); err != nil {
		return nil, err
	}
	return raw, nil
}
