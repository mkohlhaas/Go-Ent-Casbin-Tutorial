// Package adapter implements a custom casbin.Adapter that wraps the
// application's own ent client. Unlike entadapter.NewAdapter (which opens
// its own ent client), this adapter uses the client you already have —
// a single connection pool, a single Schema.Create, one SQLite file.
//
// This is the "app-client owns everything" approach: the application's
// ent schema includes CasbinRule alongside View, Position, User, Account,
// and the adapter translates casbin calls into ent queries on CasbinRule.
package adapter

import (
	"context"
	"strings"

	"github.com/casbin/casbin/v3/model"
	"github.com/casbin/casbin/v3/persist"

	"go-ent-casbin-tutorial/app-client/ent"
	"go-ent-casbin-tutorial/app-client/ent/casbinrule"
)

// Adapter bridges casbin and the application's ent client.
type Adapter struct {
	client *ent.Client
	ctx    context.Context
}

// NewAdapter creates a custom adapter backed by the given ent client.
// The client's schema must include the CasbinRule entity.
func NewAdapter(client *ent.Client) *Adapter {
	return &Adapter{
		client: client,
		ctx:    context.Background(),
	}
}

// LoadPolicy loads all policy rules from storage into the model.
func (a *Adapter) LoadPolicy(model model.Model) error {
	rules, err := a.client.CasbinRule.Query().All(a.ctx)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		line := casbinRuleToLine(rule)
		if err := persist.LoadPolicyLine(line, model); err != nil {
			return err
		}
	}
	return nil
}

// SavePolicy writes all policy rules from the model to storage.
// It deletes all existing rules and re-inserts them from the model.
func (a *Adapter) SavePolicy(model model.Model) error {
	if _, err := a.client.CasbinRule.Delete().Exec(a.ctx); err != nil {
		return err
	}

	for ptype, ast := range model["p"] {
		for _, rule := range ast.Policy {
			if _, err := a.createRule(a.client.CasbinRule.Create(), ptype, rule).Save(a.ctx); err != nil {
				return err
			}
		}
	}
	for ptype, ast := range model["g"] {
		for _, rule := range ast.Policy {
			if _, err := a.createRule(a.client.CasbinRule.Create(), ptype, rule).Save(a.ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

// AddPolicy adds a single policy rule to storage.
func (a *Adapter) AddPolicy(sec string, ptype string, rule []string) error {
	_, err := a.createRule(a.client.CasbinRule.Create(), ptype, rule).Save(a.ctx)
	return err
}

// RemovePolicy removes a single policy rule from storage.
func (a *Adapter) RemovePolicy(sec string, ptype string, rule []string) error {
	instance := ruleToCasbinRule(ptype, rule)
	_, err := a.client.CasbinRule.Delete().
		Where(
			casbinrule.PtypeEQ(instance.Ptype),
			casbinrule.V0EQ(instance.V0),
			casbinrule.V1EQ(instance.V1),
			casbinrule.V2EQ(instance.V2),
			casbinrule.V3EQ(instance.V3),
			casbinrule.V4EQ(instance.V4),
			casbinrule.V5EQ(instance.V5),
		).
		Exec(a.ctx)
	return err
}

// RemoveFilteredPolicy removes policy rules matching a field filter.
// fieldIndex is the starting position in the rule (0 = Ptype, 1 = V0, ...).
// fieldValues are the values to match at those positions.
func (a *Adapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	rules, err := a.client.CasbinRule.Query().
		Where(casbinrule.PtypeEQ(ptype)).
		All(a.ctx)
	if err != nil {
		return err
	}

	var toDelete []int
	for _, rule := range rules {
		match := true
		for i, v := range fieldValues {
			fieldIdx := fieldIndex + i
			if fieldIdx >= 0 && fieldIdx <= 6 && v != "" {
				ruleValue := ruleFieldByIndex(rule, fieldIdx)
				if ruleValue != v {
					match = false
					break
				}
			}
		}
		if match {
			toDelete = append(toDelete, rule.ID)
		}
	}

	if len(toDelete) > 0 {
		_, err = a.client.CasbinRule.Delete().
			Where(casbinrule.IDIn(toDelete...)).
			Exec(a.ctx)
	}
	return err
}

// LoadPolicyLine parses a single policy line and adds it to the model.
func (a *Adapter) LoadPolicyLine(line string, model model.Model) error {
	return persist.LoadPolicyLine(line, model)
}

// AddPolicies adds multiple policy rules at once.
func (a *Adapter) AddPolicies(sec string, ptype string, rules [][]string) error {
	for _, rule := range rules {
		if err := a.AddPolicy(sec, ptype, rule); err != nil {
			return err
		}
	}
	return nil
}

// RemovePolicies removes multiple policy rules at once.
func (a *Adapter) RemovePolicies(sec string, ptype string, rules [][]string) error {
	for _, rule := range rules {
		if err := a.RemovePolicy(sec, ptype, rule); err != nil {
			return err
		}
	}
	return nil
}

// createRule builds a CasbinRuleCreate builder from a ptype and rule slice.
func (a *Adapter) createRule(builder *ent.CasbinRuleCreate, ptype string, rule []string) *ent.CasbinRuleCreate {
	builder.SetPtype(ptype)
	if len(rule) > 0 {
		builder.SetV0(rule[0])
	}
	if len(rule) > 1 {
		builder.SetV1(rule[1])
	}
	if len(rule) > 2 {
		builder.SetV2(rule[2])
	}
	if len(rule) > 3 {
		builder.SetV3(rule[3])
	}
	if len(rule) > 4 {
		builder.SetV4(rule[4])
	}
	if len(rule) > 5 {
		builder.SetV5(rule[5])
	}
	return builder
}

// ruleToCasbinRule creates a CasbinRule value from ptype and rule for matching.
func ruleToCasbinRule(ptype string, rule []string) *ent.CasbinRule {
	instance := &ent.CasbinRule{Ptype: ptype}
	if len(rule) > 0 {
		instance.V0 = rule[0]
	}
	if len(rule) > 1 {
		instance.V1 = rule[1]
	}
	if len(rule) > 2 {
		instance.V2 = rule[2]
	}
	if len(rule) > 3 {
		instance.V3 = rule[3]
	}
	if len(rule) > 4 {
		instance.V4 = rule[4]
	}
	if len(rule) > 5 {
		instance.V5 = rule[5]
	}
	return instance
}

// casbinRuleToLine converts a CasbinRule entity back to a casbin policy line.
func casbinRuleToLine(rule *ent.CasbinRule) string {
	parts := []string{rule.Ptype}
	for _, v := range []string{rule.V0, rule.V1, rule.V2, rule.V3, rule.V4, rule.V5} {
		if v != "" {
			parts = append(parts, v)
		}
	}
	return strings.Join(parts, ", ")
}

// ruleFieldByIndex returns the field value at the given index
// (0 = Ptype, 1 = V0, ..., 6 = V5).
func ruleFieldByIndex(rule *ent.CasbinRule, index int) string {
	fields := []string{rule.Ptype, rule.V0, rule.V1, rule.V2, rule.V3, rule.V4, rule.V5}
	if index >= 0 && index < len(fields) {
		return fields[index]
	}
	return ""
}

// Ensure Adapter implements persist.Adapter.
var _ persist.Adapter = (*Adapter)(nil)
