package accesslist

import (
	"context"

	"github.com/mrmmg/gonix/internal/audit"
	"github.com/mrmmg/gonix/internal/lock"
)

// Service is a Store whose changes are serialised by the write lock and
// recorded in the audit log (with the panel user, when the context has
// one). Reads come from the embedded Store. htpasswd files are not Nginx
// configuration, so no `nginx -t` is needed.
type Service struct {
	*Store
	Lock  *lock.Lock
	Audit *audit.Logger
}

func (s *Service) write(ctx context.Context, action, target string, f func() error) error {
	release, err := s.Lock.Acquire(ctx)
	if err != nil {
		return err
	}
	defer release()
	err = f()
	if s.Audit != nil {
		res := audit.ResultSuccess
		if err != nil {
			res = audit.ResultFailure
		}
		_ = s.Audit.Log(audit.NewEntry(ctx, action, target, res, err))
	}
	return err
}

// Create makes a new, empty access list.
func (s *Service) Create(ctx context.Context, name string) error {
	return s.write(ctx, "accesslist_created", name, func() error { return s.Store.Create(name) })
}

// Delete removes an access list.
func (s *Service) Delete(ctx context.Context, name string) error {
	return s.write(ctx, "accesslist_deleted", name, func() error { return s.Store.Delete(name) })
}

// AddUser adds a user. The password is never written to the audit log.
func (s *Service) AddUser(ctx context.Context, list, user, password string) error {
	return s.write(ctx, "accesslist_user_added", list+"/"+user, func() error { return s.Store.AddUser(list, user, password) })
}

// RemoveUser removes a user.
func (s *Service) RemoveUser(ctx context.Context, list, user string) error {
	return s.write(ctx, "accesslist_user_removed", list+"/"+user, func() error { return s.Store.RemoveUser(list, user) })
}

// SetPassword changes a user's password.
func (s *Service) SetPassword(ctx context.Context, list, user, password string) error {
	return s.write(ctx, "accesslist_password_changed", list+"/"+user, func() error { return s.Store.SetPassword(list, user, password) })
}
