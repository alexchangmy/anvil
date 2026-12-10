package invalid

import "github.com/alexchangmy/anvil/validation"

import "anvil.test/consumer/articles"

// A translated-input rule applies only to a locale-keyed map field.
var _ = validation.Rules(articles.ArticleInputValidationFields().Slug, articles.ArticleSlots.Title.Rule())
