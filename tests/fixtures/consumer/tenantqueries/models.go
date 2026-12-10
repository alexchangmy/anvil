// Package tenantqueries exercises model global scopes, set-based writes, pivot
// synchronization and lookup defaults for a tenant-scoped document model.
package tenantqueries

import (
	"context"
	"time"

	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// TenantID identifies the tenant whose documents a request may use.
type TenantID string

type tenantKey struct{}

// WithTenant carries the request's tenant as typed context metadata.
func WithTenant(ctx context.Context, tenant TenantID) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenant)
}

// TenantFrom reads the request's tenant explicitly.
func TenantFrom(ctx context.Context) (TenantID, bool) {
	tenant, ok := ctx.Value(tenantKey{}).(TenantID)
	return tenant, ok && tenant != ""
}

//anvil:model table=tenant_documents var=Documents key=ID scopes=documentScopes identity=false
type Document struct {
	ID        model.ID[Document]
	TenantID  TenantID
	Title     string
	Published bool `anvil:"role=column"`
	Views     int64
	CreatedAt time.Time                 `anvil:"role=created-at"`
	UpdatedAt time.Time                 `anvil:"role=updated-at"`
	DeletedAt value.Nullable[time.Time] `anvil:"role=soft-delete"`
	Tags      relation.Through[Tag, DocumentTag]
}

type TagCode string

//anvil:model table=tenant_tags var=Tags key=Code identity=false
type Tag struct {
	Code      TagCode
	Name      string
	Documents relation.Through[Document, DocumentTag]
}

// doc-example:begin document-tag-pivot

//anvil:model table=tenant_document_tags var=DocumentTags key=ID identity=false
type DocumentTag struct {
	ID         model.ID[DocumentTag]
	DocumentID model.ID[Document] `anvil:"role=column"`
	TagCode    TagCode
	Weight     int64
	CreatedAt  time.Time `anvil:"role=created-at"`
	UpdatedAt  time.Time `anvil:"role=updated-at"`
}

// doc-example:end document-tag-pivot
