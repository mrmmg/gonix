package cli

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/mrmmg/gonix/internal/errorpages"
)

func init() {
	register(
		command{path: "accesslist create", args: "<name>", summary: "Create an empty Basic Auth access list", write: true, run: accessListCreate},
		command{path: "accesslist delete", args: "<name> --yes", summary: "Delete an access list (hosts that use it keep pointing at the missing file)", write: true, run: accessListDelete},
		command{path: "accesslist user add", args: "<list> <user>   (password on stdin)", summary: "Add a user to an access list", write: true, run: accessListUser("add")},
		command{path: "accesslist user passwd", args: "<list> <user>   (password on stdin)", summary: "Change a user's password", write: true, run: accessListUser("passwd")},
		command{path: "accesslist user remove", args: "<list> <user>", summary: "Remove a user from an access list", write: true, run: accessListUser("remove")},

		command{path: "errorpages create", args: "<name> --dir DIR --codes \"404 502\" [--template FILE --placeholder TEXT]", summary: "Create an error pages snippet", write: true, run: errorPagesSave(true)},
		command{path: "errorpages update", args: "<name> --dir DIR --codes \"404 502\" [--template FILE --placeholder TEXT]", summary: "Change an error pages snippet", write: true, run: errorPagesSave(false)},
		command{path: "errorpages delete", args: "<name> --yes", summary: "Delete an unused error pages snippet", write: true, run: errorPagesDelete},
	)
}

func accessListCreate(e *env, args []string) error {
	name, err := nameArg(flag.NewFlagSet("accesslist create", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	if e.DryRun {
		e.plan.RecordNote("create access list " + name)
		return e.done("")
	}
	if err := e.svc.AccessLists.Create(context.Background(), name); err != nil {
		return err
	}
	return e.done("Access list " + name + " created.")
}

func accessListDelete(e *env, args []string) error {
	name, err := nameArg(flag.NewFlagSet("accesslist delete", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	if err := e.confirm("deleting access list " + name); err != nil {
		return err
	}
	if e.DryRun {
		e.plan.RecordNote("delete access list " + name)
		return e.done("")
	}
	if err := e.svc.AccessLists.Delete(context.Background(), name); err != nil {
		return err
	}
	return e.done("Access list " + name + " deleted.")
}

func accessListUser(op string) func(e *env, args []string) error {
	return func(e *env, args []string) error {
		pos, err := parseFlags(flag.NewFlagSet("accesslist user "+op, flag.ContinueOnError), args)
		if err != nil {
			return err
		}
		if err := exactArgs(pos, 2); err != nil {
			return err
		}
		list, user := pos[0], pos[1]
		if e.DryRun {
			e.plan.RecordNote(fmt.Sprintf("accesslist user %s: %s in %s", op, user, list))
			return e.done("")
		}
		ctx := context.Background()
		switch op {
		case "remove":
			err = e.svc.AccessLists.RemoveUser(ctx, list, user)
		default:
			var pw string
			if pw, err = readSecret("the password"); err != nil {
				return err
			}
			if op == "add" {
				err = e.svc.AccessLists.AddUser(ctx, list, user, pw)
			} else {
				err = e.svc.AccessLists.SetPassword(ctx, list, user, pw)
			}
		}
		if err != nil {
			return err
		}
		return e.done(fmt.Sprintf("User %s: %s (%s).", user, op, list))
	}
}

func errorPagesSave(create bool) func(e *env, args []string) error {
	name := "errorpages update"
	if create {
		name = "errorpages create"
	}
	return func(e *env, args []string) error {
		fs := flag.NewFlagSet(name, flag.ContinueOnError)
		dir := fs.String("dir", "", "directory with the HTML pages")
		codes := fs.String("codes", "", "error codes, e.g. \"404 502\"")
		tmpl := fs.String("template", "", "one template file for every code (template mode)")
		ph := fs.String("placeholder", errorpages.DefaultPlaceholder, "text replaced with the status code (template mode)")
		pos, err := parseFlags(fs, args)
		if err != nil {
			return err
		}
		if err := exactArgs(pos, 1); err != nil {
			return err
		}
		list, err := errorpages.ParseCodes(*codes)
		if err != nil {
			return usageErr("--codes: %v", err)
		}
		sn := errorpages.Snippet{Name: pos[0], Directory: strings.TrimSuffix(*dir, "/"), Codes: list}
		if *tmpl != "" {
			sn.Template, sn.Placeholder = *tmpl, *ph
		}
		if err := sn.Validate(); err != nil {
			return usageErr("%v", err)
		}
		if e.DryRun {
			content, err := e.svc.ErrorPages.Store.Render(sn)
			if err != nil {
				return err
			}
			e.plan.RecordFile(e.svc.ErrorPages.Store.Path(sn.Name), &content)
			return e.done("")
		}
		if create {
			err = e.svc.ErrorPages.Create(context.Background(), sn)
		} else {
			err = e.svc.ErrorPages.Update(context.Background(), sn)
		}
		if err != nil {
			return err
		}
		return e.done("Error pages snippet " + sn.Name + " saved.")
	}
}

func errorPagesDelete(e *env, args []string) error {
	name, err := nameArg(flag.NewFlagSet("errorpages delete", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	if err := e.confirm("deleting error pages snippet " + name); err != nil {
		return err
	}
	if e.DryRun {
		e.plan.RecordFile(e.svc.ErrorPages.Store.Path(name), nil)
		return e.done("")
	}
	if err := e.svc.ErrorPages.Delete(context.Background(), name); err != nil {
		return err
	}
	return e.done("Error pages snippet " + name + " deleted.")
}
