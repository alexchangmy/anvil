package reports

import (
	"anvil.test/consumer/models"

	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin outer-joined-text
type referralAlias struct{}
type sponsorAlias struct{}
type ReferralScope = rows.Left[rows.Alias[referralAlias, models.User], rows.Alias[sponsorAlias, models.User]]

func ReferralTextFilters() (datatable.FilterSource[ReferralScope, value.Nullable[string]], datatable.FilterSource[ReferralScope, value.Nullable[string]]) {
	referrals := rows.As[referralAlias](models.Users.Query(), "referral")
	sponsors := rows.As[sponsorAlias](models.Users.Query(), "sponsor")
	joined := rows.LeftJoin(referrals, sponsors, rows.On(
		expr.At(rows.Scope(referrals), models.Users.IntroducerID),
		expr.At(rows.Scope(sponsors), models.Users.ID),
	))
	sponsor := rows.NullableRightScope(joined, rows.Scope(sponsors))
	text := anvilhttp.StringQuery[string]()
	email := expr.TextNullableRowValue(expr.AtNullable(sponsor, models.Users.Email))
	nickname := expr.TextNullableRowValue(expr.AtNullableValue(sponsor, models.Users.Nickname))
	return datatable.NullableWhere(text, expr.NullableTextFilter(email)),
		datatable.NullableWhere(text, expr.NullableTextFilter(nickname))
}

// doc-example:end outer-joined-text

// doc-example:begin nullable-ordered-filter
func MeasurementScoreFilter() datatable.FilterSource[models.Measurement, value.Nullable[float64]] {
	score := expr.OrderNullableRow(expr.Value(models.Measurements.Score))
	return datatable.NullableWhere(anvilhttp.FloatQuery[float64](), expr.NullableOrderFilter(score))
}

// doc-example:end nullable-ordered-filter
