package api

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/starkbank/sdk-go/starkbank"
	Transaction "github.com/starkbank/sdk-go/starkbank/transaction"
	"github.com/starkinfra/core-go/starkcore/key"
	"github.com/starkinfra/core-go/starkcore/user/apiclient"
	"github.com/starkinfra/core-go/starkcore/user/project"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/stretchr/testify/assert"
)

// fakeTransport replaces only the outgoing HTTP call: signing and headers run for real.
type fakeTransport struct {
	status   int
	body     string
	recorded []*http.Request
}

func (f *fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	f.recorded = append(f.recorded, req)
	return &http.Response{
		StatusCode: f.status,
		Body:       io.NopCloser(strings.NewReader(f.body)),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func useFakeApi(t *testing.T, status int, body string) *fakeTransport {
	fake := &fakeTransport{status: status, body: body}
	original := http.DefaultTransport
	http.DefaultTransport = fake
	t.Cleanup(func() { http.DefaultTransport = original })
	return fake
}

func useDefaultUser(t *testing.T, defaultUser user.User) {
	original := starkbank.User
	starkbank.User = defaultUser
	t.Cleanup(func() { starkbank.User = original })
}

func exampleApiClient(workspaceId string) apiclient.ApiClient {
	privateKey, _ := key.Create("")
	return apiclient.ApiClient{
		Id:          "5656565656565656",
		PrivateKey:  privateKey,
		Environment: "sandbox",
		WorkspaceId: workspaceId,
	}
}

func assertSentAccessId(t *testing.T, accessId string, user user.User) {
	fake := useFakeApi(t, 200, `{"transactions": [], "cursor": null}`)

	_, _, err := Transaction.Page(nil, user)

	assert.Nil(t, err.Errors)
	if assert.Len(t, fake.recorded, 1) {
		assert.Equal(t, accessId, fake.recorded[0].Header.Get("Access-Id"))
		assert.NotEmpty(t, fake.recorded[0].Header.Get("Access-Signature"))
	}
}

func TestApiClientAccessId(t *testing.T) {
	assertSentAccessId(t, "api-client/5656565656565656", exampleApiClient(""))
}

func TestApiClientAccessIdWithWorkspace(t *testing.T) {
	assertSentAccessId(t, "api-client/5656565656565656/workspace/4848484848484848", exampleApiClient("4848484848484848"))
}

func TestApiClientReplace(t *testing.T) {
	original := exampleApiClient("4848484848484848")

	replaced := original.Replace("1212121212121212")

	assert.IsType(t, apiclient.ApiClient{}, replaced)
	assert.Equal(t, "api-client/5656565656565656/workspace/1212121212121212", replaced.GetAcessId())
	assert.Equal(t, "4848484848484848", original.WorkspaceId)
}

func TestApiClientAsUser(t *testing.T) {
	privateKey, _ := key.Create("")
	useDefaultUser(t, project.Project{
		Id:          "5656565656565656",
		PrivateKey:  privateKey,
		Environment: "sandbox",
	})

	assertSentAccessId(t, "api-client/5656565656565656", exampleApiClient(""))
}

func TestApiClientAsDefaultUser(t *testing.T) {
	useDefaultUser(t, exampleApiClient("4848484848484848"))

	assertSentAccessId(t, "api-client/5656565656565656/workspace/4848484848484848", nil)
}

func TestApiClientRejectedByApi(t *testing.T) {
	fake := useFakeApi(t, 400, `{"errors": [{"code": "invalidCredentials", "message": "Invalid Access-Id"}]}`)

	_, _, err := Transaction.Page(nil, exampleApiClient(""))

	assert.Len(t, fake.recorded, 1)
	if assert.Len(t, err.Errors, 1) {
		assert.Equal(t, "invalidCredentials", err.Errors[0].Code)
	}
}
