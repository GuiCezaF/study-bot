package note

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

type StudyNote struct {
	Title       string
	Date        time.Time
	Tags        []string
	Source      string
	Provider    string
	Summary     string
	KeyConcepts string
	Exercises   string
	Solutions   string
}

func (n *StudyNote) Render() string {
	tagsStr := ""
	if len(n.Tags) > 0 {
		tagsStr = "\n  - " + strings.Join(n.Tags, "\n  - ")
	} else {
		tagsStr = " []"
	}

	dateStr := n.Date.Format(time.RFC3339)

	frontmatter := fmt.Sprintf(`---
title: "%s"
date: %s
tags:%s
source: "%s"
provider: "%s"
---
`, n.Title, dateStr, tagsStr, n.Source, n.Provider)

	body := fmt.Sprintf(`## Resumo

%s

## Conceitos-chave

%s

## Exercícios

%s

## Resoluções

%s
`, n.Summary, n.KeyConcepts, n.Exercises, n.Solutions)

	return frontmatter + body
}

func Slug(title string) string {
	title = strings.ToLower(title)

	// Remove accents (simple approach for now, could be improved)
	// We'll just replace non-alphanumeric with dash for simplicity.
	re := regexp.MustCompile(`[^a-z0-9]+`)
	slug := re.ReplaceAllString(title, "-")

	slug = strings.Trim(slug, "-")

	if len(slug) > 50 {
		slug = slug[:50]
		// Avoid cutting in the middle of a word if possible, but keep it simple
		slug = strings.TrimRight(slug, "-")
	}

	return slug
}
