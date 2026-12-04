package service

import (
	"reflect"
	"testing"

	"github.com/lejianwen/rustdesk-api/v2/model"
)

func TestMustDeskDeniedActions(t *testing.T) {
	no, yes := false, true
	none, some := "", "camera, file"
	cases := []struct {
		name string
		user *model.User
		want []string
	}{
		{"unset restrictions use the default", &model.User{IsAdmin: &no}, []string{"camera", "terminal", "tunnel"}},
		{"stored restrictions are sent", &model.User{IsAdmin: &no, Restrictions: &some}, []string{"camera", "file"}},
		{"an empty list allows everything", &model.User{IsAdmin: &no, Restrictions: &none}, []string{}},
		{"admins are never restricted", &model.User{IsAdmin: &yes, Restrictions: &some}, []string{}},
	}
	for _, c := range cases {
		if got := c.user.DeniedActions(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
