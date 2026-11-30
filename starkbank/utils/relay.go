package utils

import (
	"github.com/starkbank/sdk-go/starkbank"
	Errors "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/core-go/starkcore/utils/api"
	"github.com/starkinfra/core-go/starkcore/utils/request"
	"github.com/starkinfra/core-go/starkcore/utils/rest"
)

func Page(resource map[string]string, params map[string]interface{}, user user.User) ([]byte, string, Errors.StarkErrors) {
	if user == nil {
		return rest.GetPage(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, params)
	}
	return rest.GetPage(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, params)
}

func Query(resource map[string]string, params map[string]interface{}, user user.User) (chan map[string]interface{}, chan Errors.StarkErrors) {
	if user == nil {
		return rest.GetStream(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, params)
	}
	return rest.GetStream(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, params)
}

func Get(resource map[string]string, id string, query map[string]interface{}, user user.User) ([]byte, Errors.StarkErrors) {
	if user == nil {
		return rest.GetId(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, id, query)
	}
	return rest.GetId(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, id, query)
}

func GetContent(resource map[string]string, id string, params map[string]interface{}, user user.User, content string) ([]byte, Errors.StarkErrors) {
	if user == nil {
		return rest.GetContent(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, id, content, params)
	}
	return rest.GetContent(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, id, content, params)
}

func SubResource(resource map[string]string, id string, user user.User, subResource map[string]string) ([]byte, Errors.StarkErrors) {
	if user == nil {
		return rest.GetSubResource(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, id, subResource, nil)
	}
	return rest.GetSubResource(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, id, subResource, nil)
}

func PostSubResource(resource map[string]string, entity interface{}, id string, user user.User, subResource map[string]string) ([]byte, Errors.StarkErrors) {
	if user == nil {
		return rest.PostSubResource(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, nil, resource, id, subResource, entity, starkbank.Language, starkbank.Timeout)
	}
	return rest.PostSubResource(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, user, resource, id, subResource, entity, starkbank.Language, starkbank.Timeout)
}

func Multi(resource map[string]string, entities interface{}, query map[string]interface{}, user user.User) ([]byte, Errors.StarkErrors) {
	if user == nil {
		return rest.PostMulti(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, entities, query)
	}
	return rest.PostMulti(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, entities, query)
}

func Single(resource map[string]string, entity interface{}, user user.User) ([]byte, Errors.StarkErrors) {
	if user == nil {
		return rest.PostSingle(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, entity, nil)
	}
	return rest.PostSingle(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, entity, nil)
}

func Put(resource map[string]string, entities interface{}, user user.User) ([]byte, Errors.StarkErrors) {
	if user == nil {
		user = starkbank.User
	}
	response, err := request.Fetch(starkbank.Host, starkbank.SdkVersion, user, "PUT", api.Endpoint(resource), api.ApiJson(entities, resource), starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, nil, "", true)
	if err.Errors != nil {
		return nil, err
	}
	return api.FromApiJson(response.Content, resource), err
}

func Delete(resource map[string]string, id string, user user.User) ([]byte, Errors.StarkErrors) {
	if user == nil {
		return rest.DeleteId(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, id, nil)
	}
	return rest.DeleteId(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, id, nil)
}

func Patch(resource map[string]string, id string, payload map[string]interface{}, user user.User) ([]byte, Errors.StarkErrors) {
	if user == nil {
		return rest.PatchId(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, id, payload, nil)
	}
	return rest.PatchId(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, id, payload, nil)
}

func GetRaw(path string, query map[string]interface{}, user user.User, prefix string, throwError bool) (request.Response, Errors.StarkErrors) {
	if user == nil {
		return rest.GetRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, starkbank.User, query, prefix, throwError)
	}
	return rest.GetRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, user, query, prefix, throwError)
}

func PostRaw(path string, body interface{}, user user.User, query map[string]interface{}, prefix string, throwError bool) (request.Response, Errors.StarkErrors) {
	if user == nil {
		return rest.PostRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, body, starkbank.User, query, prefix, throwError)
	}
	return rest.PostRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, body, user, query, prefix, throwError)
}

func PatchRaw(path string, body interface{}, user user.User, query map[string]interface{}, prefix string, throwError bool) (request.Response, Errors.StarkErrors) {
	if user == nil {
		return rest.PatchRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, body, starkbank.User, query, prefix, throwError)
	}
	return rest.PatchRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, body, user, query, prefix, throwError)
}

func PutRaw(path string, body interface{}, user user.User, query map[string]interface{}, prefix string, throwError bool) (request.Response, Errors.StarkErrors) {
	if user == nil {
		return rest.PutRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, body, starkbank.User, query, prefix, throwError)
	}
	return rest.PutRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, body, user, query, prefix, throwError)
}

func DeleteRaw(path string, user user.User, prefix string, throwError bool) (request.Response, Errors.StarkErrors) {
	if user == nil {
		return rest.DeleteRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, starkbank.User, prefix, throwError)
	}
	return rest.DeleteRaw(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, path, user, prefix, throwError)
}

func PatchMulti(resource map[string]string, entities interface{}, query map[string]interface{}, user user.User) ([]byte, Errors.StarkErrors) {
	if user == nil {
		return rest.PatchMulti(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, starkbank.User, resource, entities, query)
	}
	return rest.PatchMulti(starkbank.SdkVersion, starkbank.Host, starkbank.ApiVersion, starkbank.Language, starkbank.Timeout, user, resource, entities, query)
}
