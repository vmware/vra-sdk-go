// Package test holds regression tests that live outside pkg/, which `make swagger` regenerates.
package test

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
	"github.com/vmware/vra-sdk-go/pkg/client/project"
	"github.com/vmware/vra-sdk-go/pkg/models"
)

// Springfox sets the discriminator of project-service definitions to a description that is never present in
// responses. These tests guard against polymorphic (interface) models being generated again for them.

const projectJSON = `{
  "id": "1", "name": "n", "orgId": "o", "description": "d", "sharedResources": true, "operationTimeout": 0,
  "administrators": [{"email": "a@example.com", "type": "user"}],
  "members": [{"email": "m@example.com", "type": "user"}],
  "viewers": [], "supervisors": [],
  "constraints": {"network": {"conditions": [{"enforcement": "HARD", "occurrence": "MUST_OCCUR", "type": "TAG",
                                              "expression": {"key": "k", "value": "v"}}]}},
  "cost": {"cost": 1.5, "costUnit": "USD"},
  "properties": {"__namingTemplate": "x", "a": "b"}
}`

type response struct{ body string }

func (r response) Code() int                  { return 200 }
func (r response) Message() string            { return "OK" }
func (r response) GetHeader(string) string    { return "" }
func (r response) GetHeaders(string) []string { return nil }
func (r response) Body() io.ReadCloser        { return io.NopCloser(bytes.NewBufferString(r.body)) }

func TestGetProjectDecodesProjectServiceResponse(t *testing.T) {
	reader := &project.GetProjectUsingGETReader{}
	res, err := reader.ReadResponse(response{projectJSON}, runtime.JSONConsumer())
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	p := res.(*project.GetProjectUsingGETOK).Payload
	if p.Properties["a"] != "b" || p.Properties["__namingTemplate"] != "x" {
		t.Errorf("properties not decoded: %v", p.Properties)
	}
	if len(p.Administrators) != 1 || len(p.Constraints["network"].Conditions) != 1 || p.Cost.CostUnit != "USD" {
		t.Errorf("nested models not decoded: %+v", p)
	}
	if err := p.Validate(strfmt.Default); err != nil {
		t.Errorf("validate: %v", err)
	}
}

func TestUpdateProjectSpecificationMarshals(t *testing.T) {
	b, err := json.Marshal(&models.UpdateProjectSpecification{Properties: map[string]string{"a": "b"}})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"properties":{"a":"b"}}` {
		t.Errorf("unexpected body: %s", b)
	}
}

func TestOtherProjectServiceModelsDecode(t *testing.T) {
	cases := map[string]interface{}{
		`{"name":"n","administrators":[{"email":"a@example.com","type":"user"}]}`: &models.ProjectSpecification{},
		`{"principals":[{"email":"a@example.com","type":"user"}]}`:                &models.ProjectPrincipalsAssignment{},
	}
	for in, out := range cases {
		if err := json.Unmarshal([]byte(in), out); err != nil {
			t.Errorf("%T: %v", out, err)
		}
	}
}
