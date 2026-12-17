package webauth

import "testing"

func TestIsSecretPath(t *testing.T) {
	for _, p := range []string{DefaultDir, DefaultDir + "/users.yaml", DefaultDir + "/secret.key", DefaultDir + "/x/y", "/tmp/anywhere/users.yaml", "secret.key"} {
		if !IsSecretPath(p) {
			t.Errorf("%s must count as secret", p)
		}
	}
	for _, p := range []string{"/etc/gonix/gonix.yaml", "/etc/gonix/webother", "/etc/nginx/sites-available/example.com", "/etc/gonix/accesslists/a.htpasswd"} {
		if IsSecretPath(p) {
			t.Errorf("%s must not count as secret", p)
		}
	}
}
