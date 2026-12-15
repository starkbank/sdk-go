package boletolink

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestBuildBodyWithoutEmails(t *testing.T) {
	assert.Equal(t, map[string]interface{}{"customerId": "1"}, buildBody("1", nil))
	assert.Equal(t, map[string]interface{}{"customerId": "1"}, buildBody("1", []string{}))
}

func TestBuildBodyWithEmails(t *testing.T) {
	body := buildBody("1", []string{"a@b.com"})
	assert.Equal(t, []string{"a@b.com"}, body["emails"])
}
