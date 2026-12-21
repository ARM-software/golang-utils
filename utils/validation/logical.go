// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// logical.go contains logical validation combinators.
//
// These helpers combine other validation rules into larger rule expressions such
// as “any of these must pass”, “exactly one must pass”, or “if rule A passes,
// rule B must also pass”. They complement ozzo-validation's default behaviour,
// which normally applies multiple rules with AND semantics.
package validation

import (
	"context"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
)

// ICompositeRule represents a mutable logical rule set.
//
// A ICompositeRule can combine both standard ozzo rules and context-aware
// rules, and can itself be used anywhere a validation.Rule or
// validation.RuleWithContext is accepted, including with validation.Validate.
type ICompositeRule interface {
	// AppendRule adds one or more non-contextual rules to the composite rule.
	AppendRule(rule ...validation.Rule)

	// AppendContextualRule adds one or more context-aware rules to the
	// composite rule.
	AppendContextualRule(rule ...validation.RuleWithContext)

	validation.Rule
	validation.RuleWithContext
}

// compositeRule is the shared implementation for logical rule sets such as
// Any, All, and None.
type compositeRule struct {
	rules            []validation.Rule
	rulesWithContext []validation.RuleWithContext
}

// AppendRule adds one or more non-contextual rules to the composite rule.
func (r *compositeRule) AppendRule(rule ...validation.Rule) {
	r.rules = append(r.rules, collection.Filter(rule, func(item validation.Rule) bool {
		return item != nil
	})...)
}

// AppendContextualRule adds one or more context-aware rules to the
// composite rule.
func (r *compositeRule) AppendContextualRule(rule ...validation.RuleWithContext) {
	r.rulesWithContext = append(r.rulesWithContext, collection.Filter(rule, func(item validation.RuleWithContext) bool {
		return item != nil
	})...)
}

// verify evaluates all configured rules against v and returns one error per
// rule, preserving nil entries for rules that passed validation.
//
// Context-aware rules are evaluated with the provided context. Non-contextual
// rules are evaluated only while the context remains valid.
func (r *compositeRule) verify(context context.Context, v any) (verification []error) {
	replayableValue, err := replayableValidationValue(v)
	if err != nil {
		return []error{err}
	}
	verification = collection.Map[validation.RuleWithContext, error](collection.Filter(r.rulesWithContext, func(rule validation.RuleWithContext) bool {
		return rule != nil
	}), func(sr validation.RuleWithContext) error {
		return sr.ValidateWithContext(context, replayableValue)
	})
	verification = append(verification, collection.Map[validation.Rule, error](collection.Filter(r.rules, func(rule validation.Rule) bool {
		return rule != nil
	}), func(sr validation.Rule) error {
		err := parallelisation.DetermineContextError(context)
		if err != nil {
			return err
		}
		return sr.Validate(replayableValue)
	})...)
	return
}

// summariseErrors joins all non-nil validation errors into a single error.
func summariseErrors(errors []error) error {
	return commonerrors.Join(collection.Filter(errors, func(err error) bool { return err != nil })...)
}

func countSuccessfulRules(errors []error) int {
	return collection.CountBy(errors, func(err error) bool {
		return err == nil
	})
}

func firstContextError(errors []error) error {
	err, ok := collection.FirstBy(errors, func(err error) bool {
		return commonerrors.Any(err, context.Canceled, context.DeadlineExceeded)
	})
	if ok {
		return err
	}
	return nil
}

// anyRule succeeds if at least one nested rule succeeds.
type anyRule struct {
	compositeRule
}

// Validate applies OR semantics to the configured rules and returns nil if at
// least one rule passes.
//
// This differs from validation.Validate, which applies AND semantics across
// the supplied rules.
func (r *anyRule) Validate(v any) error {
	errors := r.verify(context.Background(), v)
	return r.checkAny(errors)
}

// checkAny returns an invalid-value error if none of the evaluated rules
// succeeded.
func (r *anyRule) checkAny(errors []error) error {
	if err := firstContextError(errors); err != nil {
		return err
	}
	if countSuccessfulRules(errors) == 0 {
		return commonerrors.WrapError(commonerrors.ErrInvalid, summariseErrors(errors), "")
	}
	return nil
}

// ValidateWithContext applies OR semantics to the configured rules using ctx
// and returns nil if at least one rule passes.
func (r *anyRule) ValidateWithContext(ctx context.Context, v any) error {
	errors := r.verify(ctx, v)
	return r.checkAny(errors)
}

// NewAnyCompositeRule returns an empty composite rule with OR semantics.
//
// The returned rule succeeds if at least one appended rule succeeds, unlike
// validation.Validate which requires all supplied rules to succeed.
func NewAnyCompositeRule() ICompositeRule {
	return &anyRule{}
}

// NewAnyRule returns a rule that succeeds if at least one of the provided
// rules succeeds.
//
// This complements validation.Validate, where multiple rules are normally
// combined with AND semantics.
func NewAnyRule(rule ...validation.Rule) validation.Rule {
	c := NewAnyCompositeRule()
	c.AppendRule(rule...)
	return c
}

// NewAnyRuleWithContext returns a context-aware rule that succeeds if at
// least one of the provided context-aware rules succeeds.
//
// This complements validation.Validate and validation.ValidateWithContext,
// where multiple rules are normally combined with AND semantics.
func NewAnyRuleWithContext(rule ...validation.RuleWithContext) validation.RuleWithContext {
	c := NewAnyCompositeRule()
	c.AppendContextualRule(rule...)
	return c
}

// allRule succeeds only if all nested rules succeed.
type allRule struct {
	compositeRule
}

// Validate applies AND semantics to the configured rules and returns nil only
// if all rules pass.
//
// This matches the behaviour of validation.Validate when multiple rules are
// supplied.
func (r *allRule) Validate(v any) error {
	errors := r.verify(context.Background(), v)
	return r.checkAll(errors)
}

// checkAll returns an invalid-value error if any evaluated rule failed.
func (r *allRule) checkAll(errors []error) error {
	if err := firstContextError(errors); err != nil {
		return err
	}
	if countSuccessfulRules(errors) != len(errors) {
		return commonerrors.WrapError(commonerrors.ErrInvalid, summariseErrors(errors), "")
	}
	return nil
}

// ValidateWithContext applies AND semantics to the configured rules using ctx
// and returns nil only if all rules pass.
func (r *allRule) ValidateWithContext(ctx context.Context, v any) error {
	errors := r.verify(ctx, v)
	return r.checkAll(errors)
}

// NewAllCompositeRule returns an empty composite rule with AND semantics.
//
// The returned rule succeeds only if all appended rules succeed, matching the
// behaviour of validation.Validate.
func NewAllCompositeRule() ICompositeRule {
	return &allRule{}
}

// NewAllRule returns a rule that succeeds only if all of the provided rules
// succeed.
//
// This is equivalent to grouping the same rules under validation.Validate.
func NewAllRule(rule ...validation.Rule) validation.Rule {
	c := NewAllCompositeRule()
	c.AppendRule(rule...)
	return c
}

// NewAllRuleWithContext returns a context-aware rule that succeeds only if
// all of the provided context-aware rules succeed.
//
// This is equivalent to grouping the same rules under
// validation.ValidateWithContext.
func NewAllRuleWithContext(rule ...validation.RuleWithContext) validation.RuleWithContext {
	c := NewAllCompositeRule()
	c.AppendContextualRule(rule...)
	return c
}

// noneRule succeeds only if none of the nested rules succeed.
type noneRule struct {
	compositeRule
}

// Validate applies NONE semantics to the configured rules and returns nil only
// if none of the rules pass.
//
// This provides the inverse of the usual validation.Validate behaviour.
func (r *noneRule) Validate(v any) error {
	errors := r.verify(context.Background(), v)
	return r.checkNone(errors)
}

// checkNone returns an invalid-value error if any evaluated rule succeeded.
func (r *noneRule) checkNone(errors []error) error {
	if err := firstContextError(errors); err != nil {
		return err
	}
	if countSuccessfulRules(errors) > 0 {
		return commonerrors.New(commonerrors.ErrInvalid, "must not match any of the rules")
	}
	return nil
}

// ValidateWithContext applies NONE semantics to the configured rules using ctx
// and returns nil only if none of the rules pass.
func (r *noneRule) ValidateWithContext(ctx context.Context, v any) error {
	errors := r.verify(ctx, v)
	return r.checkNone(errors)
}

// NewNoneCompositeRule returns an empty composite rule with NONE semantics.
//
// The returned rule succeeds only if none of the appended rules succeed.
func NewNoneCompositeRule() ICompositeRule {
	return &noneRule{}
}

// NewNoneRule returns a rule that succeeds only if none of the provided rules
// succeed.
//
// This is useful when a value must not match any rule in a given set.
func NewNoneRule(rule ...validation.Rule) validation.Rule {
	c := NewNoneCompositeRule()
	c.AppendRule(rule...)
	return c
}

// NewNoneRuleWithContext returns a context-aware rule that succeeds only if
// none of the provided context-aware rules succeed.
func NewNoneRuleWithContext(rule ...validation.RuleWithContext) validation.RuleWithContext {
	c := NewNoneCompositeRule()
	c.AppendContextualRule(rule...)
	return c
}

type atMostRule struct {
	compositeRule
	max int
}

// Validate succeeds if no more than max nested rules succeed.
func (r *atMostRule) Validate(v any) error {
	errors := r.verify(context.Background(), v)
	return r.checkAtMost(errors)
}

func (r *atMostRule) checkAtMost(errors []error) error {
	if err := firstContextError(errors); err != nil {
		return err
	}
	if countSuccessfulRules(errors) > r.max {
		return commonerrors.WrapErrorf(commonerrors.ErrInvalid, summariseErrors(errors), "must match at most %d rules", r.max)
	}
	return nil
}

// ValidateWithContext succeeds if no more than max nested rules succeed.
func (r *atMostRule) ValidateWithContext(ctx context.Context, v any) error {
	errors := r.verify(ctx, v)
	return r.checkAtMost(errors)
}

// NewAtMostCompositeRule returns an empty composite rule that succeeds if no
// more than max appended rules succeed.
func NewAtMostCompositeRule(max int) ICompositeRule {
	return &atMostRule{max: max}
}

// AtMost returns a rule that succeeds if no more than max of the provided rules
// succeed.
func AtMost(max int, rule ...validation.Rule) validation.Rule {
	c := NewAtMostCompositeRule(max)
	c.AppendRule(rule...)
	return c
}

// AtMostWithContext returns a context-aware rule that succeeds if no more than
// max of the provided context-aware rules succeed.
func AtMostWithContext(max int, rule ...validation.RuleWithContext) validation.RuleWithContext {
	c := NewAtMostCompositeRule(max)
	c.AppendContextualRule(rule...)
	return c
}

type exactlyRule struct {
	compositeRule
	n int
}

// Validate succeeds if exactly `n` nested rules succeed.
func (r *exactlyRule) Validate(v any) error {
	errors := r.verify(context.Background(), v)
	return r.checkExactly(errors)
}

func (r *exactlyRule) checkExactly(errors []error) error {
	if err := firstContextError(errors); err != nil {
		return err
	}
	if countSuccessfulRules(errors) != r.n {
		return commonerrors.WrapErrorf(commonerrors.ErrInvalid, summariseErrors(errors), "must match exactly %d of %d rules", r.n, len(errors))
	}
	return nil
}

// ValidateWithContext succeeds if exactly `n` nested rules succeed.
func (r *exactlyRule) ValidateWithContext(ctx context.Context, v any) error {
	errors := r.verify(ctx, v)
	return r.checkExactly(errors)
}

// NewExactlyCompositeRule returns an empty composite rule that succeeds if
// exactly `n` appended rules succeed.
func NewExactlyCompositeRule(n int) ICompositeRule {
	return &exactlyRule{n: n}
}

// Exactly returns a rule that succeeds if exactly `n` of the provided rules
// succeed.
func Exactly(n int, rule ...validation.Rule) validation.Rule {
	c := NewExactlyCompositeRule(n)
	c.AppendRule(rule...)
	return c
}

// ExactlyWithContext returns a context-aware rule that succeeds if exactly `n`
// of the provided context-aware rules succeed.
func ExactlyWithContext(n int, rule ...validation.RuleWithContext) validation.RuleWithContext {
	c := NewExactlyCompositeRule(n)
	c.AppendContextualRule(rule...)
	return c
}

// NOf returns a rule that succeeds only if exactly `n` of the provided rules
// succeed.
//
// In other words, this is an “N of these rules must pass” combinator.
//
// Example: `NOf(1, is.Email, is.UUID)` accepts a valid email or a valid UUID,
// but rejects values that satisfy neither rule and values that satisfy more than
// one rule.
//
// References:
//   - Exactly-one style constraints in validation logic:
//     https://en.wikipedia.org/wiki/Exclusive_or
//   - JSON Schema oneOf (related concept):
//     https://json-schema.org/understanding-json-schema/reference/combining#oneof
//
// It is a readability-oriented alias for [Exactly].
func NOf(n int, rule ...validation.Rule) validation.Rule {
	return Exactly(n, rule...)
}

// NOfWithContext returns a context-aware rule that succeeds only if exactly
// `n` of the provided context-aware rules succeed.
//
// In other words, this is the context-aware form of “N of these rules must
// pass”.
//
// Example: `NOfWithContext(1, emailRule, uuidRule)` accepts a value only when
// exactly one of the supplied contextual rules succeeds.
//
// References:
//   - Exactly-one style constraints in validation logic:
//     https://en.wikipedia.org/wiki/Exclusive_or
//   - JSON Schema oneOf (related concept):
//     https://json-schema.org/understanding-json-schema/reference/combining#oneof
//
// It is a readability-oriented alias for [ExactlyWithContext].
func NOfWithContext(n int, rule ...validation.RuleWithContext) validation.RuleWithContext {
	return ExactlyWithContext(n, rule...)
}

type atLeastRule struct {
	compositeRule
	min int
}

// Validate succeeds if at least min nested rules succeed.
func (r *atLeastRule) Validate(v any) error {
	errors := r.verify(context.Background(), v)
	return r.checkAtLeast(errors)
}

func (r *atLeastRule) checkAtLeast(errors []error) error {
	if err := firstContextError(errors); err != nil {
		return err
	}
	if countSuccessfulRules(errors) < r.min {
		return commonerrors.WrapErrorf(commonerrors.ErrInvalid, summariseErrors(errors), "must match at least %d of %d rules", r.min, len(errors))
	}
	return nil
}

// ValidateWithContext succeeds if at least min nested rules succeed.
func (r *atLeastRule) ValidateWithContext(ctx context.Context, v any) error {
	errors := r.verify(ctx, v)
	return r.checkAtLeast(errors)
}

// NewAtLeastCompositeRule returns an empty composite rule that succeeds if at
// least min appended rules succeed.
func NewAtLeastCompositeRule(min int) ICompositeRule {
	return &atLeastRule{min: min}
}

// AtLeast returns a rule that succeeds if at least min of the provided rules
// succeed.
func AtLeast(min int, rule ...validation.Rule) validation.Rule {
	c := NewAtLeastCompositeRule(min)
	c.AppendRule(rule...)
	return c
}

// AtLeastWithContext returns a context-aware rule that succeeds if at least min
// of the provided context-aware rules succeed.
func AtLeastWithContext(min int, rule ...validation.RuleWithContext) validation.RuleWithContext {
	c := NewAtLeastCompositeRule(min)
	c.AppendContextualRule(rule...)
	return c
}

// Implies returns a rule that succeeds when antecedent fails, or when both the
// antecedent and consequent rules succeed.
//
// This is the logical implication combinator: `antecedent -> consequent`.
func Implies(antecedent, consequent validation.Rule) validation.Rule {
	return validation.By(func(value any) error {
		if antecedent == nil || consequent == nil {
			return nil
		}
		replayableValue, err := replayableValidationValue(value)
		if err != nil {
			return err
		}
		err = validation.When(antecedent.Validate(replayableValue) == nil, consequent).Validate(replayableValue)
		if err != nil {
			return commonerrors.WrapError(commonerrors.ErrInvalid, err, "")
		}
		return nil
	})
}

type impliesWithContextRule struct {
	antecedent validation.RuleWithContext
	consequent validation.RuleWithContext
}

// ImpliesWithContext returns a context-aware implication rule.
//
// It succeeds when antecedent fails, or when both the antecedent and consequent
// rules succeed.
func ImpliesWithContext(antecedent, consequent validation.RuleWithContext) validation.RuleWithContext {
	return &impliesWithContextRule{antecedent: antecedent, consequent: consequent}
}

func (r *impliesWithContextRule) ValidateWithContext(ctx context.Context, value any) error {
	if r == nil || r.antecedent == nil || r.consequent == nil {
		return nil
	}
	replayableValue, err := replayableValidationValue(value)
	if err != nil {
		return err
	}
	if err := r.antecedent.ValidateWithContext(ctx, replayableValue); err != nil {
		return nil
	}
	if err := r.consequent.ValidateWithContext(ctx, replayableValue); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "")
	}
	return nil
}

// IfThenElse returns a rule that evaluates ifRule first and then selects which
// branch rule to apply.
//
// If ifRule succeeds, thenRule is applied. Otherwise elseRule is applied. A nil
// branch is treated as a no-op branch that succeeds.
func IfThenElse(ifRule, thenRule, elseRule validation.Rule) validation.Rule {
	return validation.By(func(value any) error {
		replayableValue, err := replayableValidationValue(value)
		if err != nil {
			return err
		}
		condition := ifRule == nil || ifRule.Validate(replayableValue) == nil
		if err := validation.When(condition, ruleIfNotNil(thenRule)...).Else(ruleIfNotNil(elseRule)...).Validate(replayableValue); err != nil {
			return commonerrors.WrapError(commonerrors.ErrInvalid, err, "")
		}
		return nil
	})
}

func ruleIfNotNil(rule validation.Rule) []validation.Rule {
	if rule == nil {
		return nil
	}
	return []validation.Rule{rule}
}

type ifThenElseWithContextRule struct {
	ifRule   validation.RuleWithContext
	thenRule validation.RuleWithContext
	elseRule validation.RuleWithContext
}

// IfThenElseWithContext returns a context-aware conditional rule.
//
// If ifRule succeeds, thenRule is applied. Otherwise elseRule is applied. A nil
// branch is treated as a no-op branch that succeeds.
func IfThenElseWithContext(ifRule, thenRule, elseRule validation.RuleWithContext) validation.RuleWithContext {
	return &ifThenElseWithContextRule{ifRule: ifRule, thenRule: thenRule, elseRule: elseRule}
}

func (r *ifThenElseWithContextRule) ValidateWithContext(ctx context.Context, value any) error {
	if r == nil {
		return nil
	}
	replayableValue, err := replayableValidationValue(value)
	if err != nil {
		return err
	}
	condition := r.ifRule == nil || r.ifRule.ValidateWithContext(ctx, replayableValue) == nil
	if err := validation.When(condition, contextualRuleIfNotNil(r.thenRule)...).Else(contextualRuleIfNotNil(r.elseRule)...).ValidateWithContext(ctx, replayableValue); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "")
	}
	return nil
}

func contextualRuleIfNotNil(rule validation.RuleWithContext) []validation.Rule {
	if rule == nil {
		return nil
	}
	return []validation.Rule{validation.WithContext(func(ctx context.Context, value any) error {
		return rule.ValidateWithContext(ctx, value)
	})}
}

// NewOneOfCompositeRule returns an empty composite rule that succeeds if
// exactly one appended rule succeeds.
func NewOneOfCompositeRule() ICompositeRule {
	return &exactlyRule{n: 1}
}

// NewOneOfRule returns a rule that succeeds only if exactly one of the
// provided rules succeeds.
func NewOneOfRule(rule ...validation.Rule) validation.Rule {
	c := NewOneOfCompositeRule()
	c.AppendRule(rule...)
	return c
}

// NewOneOfRuleWithContext returns a context-aware rule that succeeds only if
// exactly one of the provided context-aware rules succeeds.
func NewOneOfRuleWithContext(rule ...validation.RuleWithContext) validation.RuleWithContext {
	c := NewOneOfCompositeRule()
	c.AppendContextualRule(rule...)
	return c
}
