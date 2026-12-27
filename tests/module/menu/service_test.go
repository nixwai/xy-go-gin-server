package menu_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/model"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/menu"
	"github.com/nixwai/xy-go-gin-server/app/module/permission"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

type auditSpy struct{ events []audit.RecordInput }

func (s *auditSpy) Record(_ context.Context, event audit.RecordInput) error {
	s.events = append(s.events, event)
	return nil
}

type driftRepo struct{ item model.Menu }

func (r driftRepo) List(context.Context) ([]model.Menu, error)            { return []model.Menu{r.item}, nil }
func (r driftRepo) FindByID(context.Context, uint64) (*model.Menu, error) { return &r.item, nil }
func (r driftRepo) FindByMenuKey(_ context.Context, key string) (*model.Menu, error) {
	if key == r.item.MenuKey {
		copy := r.item
		return &copy, nil
	}
	return nil, nil
}
func (r driftRepo) Create(_ context.Context, item *model.Menu) (*model.Menu, error) { return item, nil }
func (r driftRepo) Update(_ context.Context, _ uint64, _ map[string]any) (*model.Menu, error) {
	return &r.item, nil
}

func TestMenuSyncSeedsRegistryAndAuditsUpdates(t *testing.T) {
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	auditSpy := &auditSpy{}
	service := menu.NewService(nil, permissions, auditSpy)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	list, err := service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if list.Total != len(menu.RegisteredEntries()) || len(list.Items) != list.Total {
		t.Fatalf("unexpected menu count: %+v", list)
	}
	if list.Items[0].MenuKey != "home" || !list.Items[0].PermissionAvailable {
		t.Fatalf("unexpected first menu: %+v", list.Items[0])
	}
	var target menu.Response
	for _, item := range list.Items {
		if item.MenuKey == "operation-article" {
			target = item
			break
		}
	}
	if target.ID == "" || target.PermissionAvailable != true {
		t.Fatalf("operation-article missing: %+v", target)
	}
	title := "文章列表（新）"
	order := 2
	updated, err := service.Update(context.Background(), "1", menu.Request{ID: target.ID, Title: ginext.NullableString{Set: true, Value: &title}, Order: ginext.NullableInt{Set: true, Value: &order}})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != title || updated.Order != order || len(auditSpy.events) != 1 || auditSpy.events[0].Action != "menu.update" {
		t.Fatalf("unexpected update: %+v audit=%+v", updated, auditSpy.events)
	}
	disabled, err := service.SetActive(context.Background(), "1", target.ID, false)
	if err != nil || disabled.IsActive || len(auditSpy.events) != 2 {
		t.Fatalf("unexpected disable: %+v err=%v audit=%+v", disabled, err, auditSpy.events)
	}
}

func TestMenuInvalidIDReturnsNotFound(t *testing.T) {
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	service := menu.NewService(nil, permissions, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	title := "新标题"
	for _, err := range []error{
		func() error {
			_, e := service.Update(context.Background(), "1", menu.Request{ID: "abc", Title: ginext.NullableString{Set: true, Value: &title}})
			return e
		}(),
		func() error {
			_, e := service.Update(context.Background(), "1", menu.Request{ID: "abc"})
			return e
		}(),
		func() error { _, e := service.SetActive(context.Background(), "1", "abc", false); return e }(),
	} {
		var public *response.Error
		if !errors.As(err, &public) || public.Code != response.CodeNotFound {
			t.Fatalf("expected not-found business error, got %v", err)
		}
	}
}

func TestMenuSyncRejectsPersistedStructuralDrift(t *testing.T) {
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	bad := model.Menu{ID: 1, MenuKey: "home", Title: "工作台", Path: "/wrong", Order: 1, IsActive: true}
	service := menu.NewServiceWithRepository(driftRepo{item: bad}, permissions, nil)
	err := service.Sync(context.Background())
	if err == nil || !strings.Contains(err.Error(), "path") {
		t.Fatalf("expected structural drift error, got %v", err)
	}
}

func TestMenuTitleValidationUsesValidatorJSLength(t *testing.T) {
	permissions := permission.NewService(nil, nil)
	if err := permissions.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	service := menu.NewService(nil, permissions, nil)
	if err := service.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	list, err := service.List(context.Background())
	if err != nil || len(list.Items) == 0 {
		t.Fatalf("menu list: %+v err=%v", list, err)
	}
	title := strings.Repeat("a", 127) + "\u2764\uFE0F"
	if _, err := service.Update(context.Background(), "1", menu.Request{ID: list.Items[0].ID, Title: ginext.NullableString{Set: true, Value: &title}}); err != nil {
		t.Fatalf("menu title at validator.js boundary rejected: %v", err)
	}
	over := strings.Repeat("a", 128) + "\u2764\uFE0F"
	if err := (menu.Request{ID: list.Items[0].ID, Title: ginext.NullableString{Set: true, Value: &over}}).Validate(); err == nil {
		t.Fatal("menu title accepted over validator.js max length")
	}
}
