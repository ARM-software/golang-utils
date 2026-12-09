// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package skills

import (
	"context"
	"html/template"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderSkillToXMLEscapesXML(t *testing.T) {
	t.Parallel()

	var rendered strings.Builder
	err := RenderSkillToXML(context.Background(), &rendered, Skill{
		Name:        `a&b`,
		Description: "<use \"quotes\" & apostrophes'>\r\n\x00",
		Location:    `/tmp/a&b/SKILL.md`,
	})
	require.NoError(t, err)
	assert.Equal(t, "<available_skills>\n<skill>\n<name>a&amp;b</name>\n<description>&lt;use &#34;quotes&#34; &amp; apostrophes&#39;&gt;&#xD;&#xA;\uFFFD</description>\n<location>/tmp/a&amp;b/SKILL.md</location>\n</skill>\n</available_skills>", rendered.String())
}

func TestRenderSkillExecutesTemplateInSkillOrder(t *testing.T) {
	t.Parallel()

	tmpl := template.Must(template.New("catalogue").Parse(`{{range .}}{{.Name}}: {{.Location}}; {{end}}`))
	skills := []Skill{
		{Name: "beta", Location: "b"},
		{Name: "alpha", Location: "z"},
		{Name: "alpha", Location: "a"},
	}

	var rendered strings.Builder
	require.NoError(t, RenderSkill(context.Background(), tmpl, &rendered, skills...))
	assert.Equal(t, "alpha: a; alpha: z; beta: b; ", rendered.String())
	assert.Equal(t, "beta", skills[0].Name)
	assert.Equal(t, "z", skills[1].Location)
}
