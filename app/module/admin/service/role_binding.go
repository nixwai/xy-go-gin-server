package service

import (
	"context"
	"errors"
	"strconv"
	"strings"

	auditcontract "github.com/nixwai/xy-go-gin-server/app/module/audit/contract"
)

// BindRole assigns an existing role to an existing administrator.
func (s *Service) BindRole(ctx context.Context, actorID, adminID, roleID string) error {
	adminValue, err := parseID(adminID)
	if err != nil {
		return notFound("管理员")
	}
	item, err := s.repository.FindByID(ctx, adminValue)
	if err != nil {
		return err
	}
	if item == nil {
		return notFound("管理员")
	}
	if s.deps.Roles == nil {
		return errors.New("角色服务未装配")
	}
	role, err := s.deps.Roles.FindByID(ctx, roleID)
	if err != nil {
		return err
	}
	if role == nil {
		return notFound("角色")
	}
	roleValue, err := parseID(roleID)
	if err != nil {
		return notFound("角色")
	}
	if err := s.repository.BindRole(ctx, adminValue, roleValue); err != nil {
		return err
	}
	return s.record(ctx, actorID, "admin.role-bind", "admin", adminID, map[string]any{"roleId": roleID})
}

// UnbindRole removes an existing administrator-role assignment.
func (s *Service) UnbindRole(ctx context.Context, actorID, adminID, roleID string) error {
	adminValue, err := parseID(adminID)
	if err != nil {
		return notFound("管理员")
	}
	item, err := s.repository.FindByID(ctx, adminValue)
	if err != nil {
		return err
	}
	if item == nil {
		return notFound("管理员")
	}
	if s.deps.Roles == nil {
		return errors.New("角色服务未装配")
	}
	role, err := s.deps.Roles.FindByID(ctx, roleID)
	if err != nil {
		return err
	}
	if role == nil {
		return notFound("角色")
	}
	roleValue, err := parseID(roleID)
	if err != nil {
		return notFound("角色")
	}
	if err := s.repository.UnbindRole(ctx, adminValue, roleValue); err != nil {
		return err
	}
	return s.record(ctx, actorID, "admin.role-unbind", "admin", adminID, map[string]any{"roleId": roleID})
}

func (s *Service) revokeSessions(ctx context.Context, id uint64) error {
	if s.deps.Sessions == nil {
		return nil
	}
	return s.deps.Sessions.RevokeAllAdminSessions(ctx, strconv.FormatUint(id, 10))
}

func (s *Service) record(ctx context.Context, actorID, action, resource, targetID string, details map[string]any) error {
	if s.deps.Audit == nil {
		return nil
	}
	var actor *string
	if strings.TrimSpace(actorID) != "" {
		actor = &actorID
	}
	var target *string
	if strings.TrimSpace(targetID) != "" {
		target = &targetID
	}
	return s.deps.Audit.Record(ctx, auditcontract.RecordInput{ActorAdminID: actor, Action: action, ResourceType: resource, TargetID: target, Details: details})
}
