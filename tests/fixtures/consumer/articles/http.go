package articles

import (
	"context"
	"errors"

	"github.com/alexchangmy/anvil/attachments"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/extensions"
	"github.com/alexchangmy/anvil/extensions/slots"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/i18n"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// ArticlePath addresses one article.
//
//anvil:path pattern=/articles/{article}
type ArticlePath struct {
	Article model.ID[Article]
}

// ArticleMediaPath addresses one article's media upload.
//
//anvil:path pattern=/articles/{article}/media
type ArticleMediaPath struct {
	Article model.ID[Article]
}

// ArticleInput creates or replaces an article's text. Translated fields are
// objects keyed by locale, for example {"en": "Hello", "ms": "Helo"}.
//
//anvil:dto http=body
type ArticleInput struct {
	Slug    string                   `json:"slug"`
	Author  string                   `json:"author"`
	Title   map[i18n.LocaleID]string `json:"title"`
	Summary map[i18n.LocaleID]string `json:"summary"`
	SEO     value.Optional[SEO]      `json:"seo,omitzero"`
}

// Gallery is the multipart part carrying gallery images.
type Gallery []anvilhttp.UploadedFile

// ArticleMedia uploads a logo and gallery images, with optional translated
// text as a JSON part.
//
//anvil:multipart http=body
type ArticleMedia struct {
	Title     value.Optional[map[i18n.LocaleID]string] `form:",json"`
	Logo      value.Optional[anvilhttp.UploadedFile]
	Galleries Gallery
}

// FileView presents one loaded attachment; attachments never serialize
// implicitly, so responses map the fields they disclose.
//
//anvil:dto role=response
type FileView struct {
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Thumbnail bool   `json:"thumbnail"`
}

// ArticleView presents an article in the request's locale.
//
//anvil:dto role=response http=response
type ArticleView struct {
	ID          model.ID[Article]        `json:"id"`
	Slug        string                   `json:"slug"`
	Title       string                   `json:"title"`
	TitleLocale i18n.LocaleID            `json:"title_locale"`
	Summary     value.Optional[string]   `json:"summary,omitzero"`
	Logo        value.Optional[FileView] `json:"logo,omitzero"`
	Galleries   []FileView               `json:"galleries"`
	SEO         value.Optional[SEO]      `json:"seo,omitzero"`
}

// ArticleList is one page of article views.
//
//anvil:dto role=response http=response
type ArticleList struct {
	Items []ArticleView `json:"items"`
}

// doc-example:begin article-service
// Service maps typed requests to slot writes and loads. Its store supplies the
// transactions; an application with ordinary tables uses its database handle.
type Service struct {
	store   *extensions.Store
	handles ArticleSlotHandles
}

// NewService binds the extension runtime once.
func NewService(store *extensions.Store, runtime slots.Runtime) *Service {
	return &Service{store: store, handles: ArticleSlots.From(runtime)}
}

// doc-example:end article-service

// Routes declares the article endpoints. Translated and file rules come from
// the model's slot policy, so validation and writes share one source.
func (s *Service) Routes() ([]anvilhttp.RouteRegistration, error) {
	// doc-example:begin article-input-rules
	input := ArticleInputValidationFields()
	textRules := validation.All(
		validation.Rules(input.Slug, validation.NonBlank[string]()),
		validation.Rules(input.Author, validation.NonBlank[string]()),
		validation.Rules(input.Title, s.handles.Title.Rule()),
		validation.Rules(input.Summary, s.handles.Summary.Rule()),
	)
	// doc-example:end article-input-rules
	// doc-example:begin slot-upload-rules
	media := ArticleMediaValidationFields()
	logo := validation.Custom(validation.Spec{ID: "articles.logo", Message: "The logo is not an accepted image."}, func(ctx context.Context, file anvilhttp.UploadedFile) (bool, error) {
		return s.handles.Logo.Accepts(ctx, file)
	})
	gallery := validation.Custom(validation.Spec{ID: "articles.gallery", Message: "The gallery image is not accepted."}, func(ctx context.Context, file anvilhttp.UploadedFile) (bool, error) {
		return s.handles.Galleries.Accepts(ctx, file)
	})
	mediaRules := validation.All(
		validation.Rules(media.Title, validation.Optional(s.handles.Title.MergeRule())),
		validation.Rules(media.Logo, validation.Optional(logo)),
		validation.Rules(media.Galleries, validation.MaxItems[Gallery](s.handles.Galleries.Describe().MaxFiles), validation.Each[Gallery](gallery)),
	)
	// doc-example:end slot-upload-rules
	articlesCreateRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "articles.create", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/articles"))
	create := anvilhttp.DefineEndpoint(articlesCreateRoute, anvilhttp.EmptyQuery(), ArticleInputBody(), ArticleViewResponse(201))
	create = anvilhttp.ValidateBody(create, textRules)

	articlesUpdateRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "articles.update", Method: anvilhttp.PUT, Access: anvilhttp.Public}, ArticlePathDescriptor())
	update := anvilhttp.DefineEndpoint(articlesUpdateRoute, anvilhttp.EmptyQuery(), ArticleInputBody(), ArticleViewResponse(200))
	update = anvilhttp.ValidateBody(update, textRules)

	articlesMediaRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "articles.media", Method: anvilhttp.POST, Access: anvilhttp.Public}, ArticleMediaPathDescriptor())
	upload := anvilhttp.DefineEndpoint(articlesMediaRoute, anvilhttp.EmptyQuery(), ArticleMediaBody(""), ArticleViewResponse(200))
	upload = anvilhttp.ValidateBody(upload, mediaRules)

	articlesShowRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "articles.show", Method: anvilhttp.GET, Access: anvilhttp.Public}, ArticlePathDescriptor())
	show := anvilhttp.DefineEndpoint(articlesShowRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), ArticleViewResponse(200))

	articlesListRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "articles.list", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/articles"))
	list := anvilhttp.DefineEndpoint(articlesListRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), ArticleListResponse(200))

	articlesDeleteRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "articles.delete", Method: anvilhttp.DELETE, Access: anvilhttp.Public}, ArticlePathDescriptor())
	remove := anvilhttp.DefineEndpoint(articlesDeleteRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

	return []anvilhttp.RouteRegistration{
		create.Handle(s.Create),
		update.Handle(s.Update),
		upload.Handle(s.Upload),
		show.Handle(s.Show),
		list.Handle(s.List),
		remove.Handle(s.Delete),
	}, nil
}

// Create writes the article, its translated text and metadata in one
// transaction, then reads it back through the same transaction.
func (s *Service) Create(ctx context.Context, in anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, ArticleInput]) (ArticleView, error) {
	var article Article
	err := s.store.Write(ctx, func(ctx context.Context, tx *database.Tx) error {
		author, err := orm.Insert(ctx, tx, Authors.Table, orm.Set(Authors.Name, in.Body.Author))
		if err != nil {
			return err
		}
		created, err := orm.Insert(ctx, tx, Articles.Table, orm.Set(Articles.Slug, in.Body.Slug), orm.Set(Articles.AuthorID, author.ID))
		if err != nil {
			return err
		}
		if err := s.writeText(ctx, tx, created, in.Body); err != nil {
			return err
		}
		article, err = orm.Require(ctx, tx, Articles.Query().With(s.handles.All()...).Where(orm.Eq(Articles.Key(), created.ID)))
		return err
	})
	if err != nil {
		return ArticleView{}, err
	}
	return s.present(ctx, article)
}

// Update replaces the article's text: SyncIn removes locales the request no
// longer sends, so an edit form sending every locale is authoritative.
func (s *Service) Update(ctx context.Context, in anvilhttp.Input[ArticlePath, anvilhttp.NoQuery, ArticleInput]) (ArticleView, error) {
	var article Article
	err := s.store.Write(ctx, func(ctx context.Context, tx *database.Tx) error {
		existing, err := orm.Require(ctx, tx, Articles.Query().Where(orm.Eq(Articles.Key(), in.Path.Article)))
		if err != nil {
			return err
		}
		updated, err := orm.Update(ctx, tx, Articles.Table.Query(), Articles.Table.Key(), existing.ID, orm.Set(Articles.Slug, in.Body.Slug))
		if err != nil {
			return err
		}
		if err := s.writeText(ctx, tx, updated, in.Body); err != nil {
			return err
		}
		article, err = orm.Require(ctx, tx, Articles.Query().With(s.handles.All()...).Where(orm.Eq(Articles.Key(), updated.ID)))
		return err
	})
	if err != nil {
		return ArticleView{}, notFound(err)
	}
	return s.present(ctx, article)
}

// doc-example:begin write-slot-values
func (s *Service) writeText(ctx context.Context, tx *database.Tx, article Article, in ArticleInput) error {
	if err := s.handles.Title.SyncIn(ctx, tx, article, in.Title); err != nil {
		return err
	}
	if err := s.handles.Summary.SyncIn(ctx, tx, article, in.Summary); err != nil {
		return err
	}
	if seo, ok := in.SEO.Get(); ok {
		return s.handles.SEO.SaveIn(ctx, tx, article, seo)
	}
	_, err := s.handles.SEO.ForgetIn(ctx, tx, article)
	return err
}

// doc-example:end write-slot-values

// Upload publishes files after the article exists. Attachments publish
// outside the text transaction; a failure leaves earlier files published.
func (s *Service) Upload(ctx context.Context, in anvilhttp.Input[ArticleMediaPath, anvilhttp.NoQuery, ArticleMedia]) (ArticleView, error) {
	article, err := s.find(ctx, in.Path.Article)
	if err != nil {
		return ArticleView{}, err
	}
	if title, ok := in.Body.Title.Get(); ok {
		if err := s.handles.Title.Save(ctx, article, title); err != nil {
			return ArticleView{}, err
		}
	}
	publication, err := s.PublishMedia(ctx, article, in.Body)
	if err != nil {
		return ArticleView{}, &MediaPublicationError{Publication: publication, cause: err}
	}
	view, err := s.Show(ctx, anvilhttp.Input[ArticlePath, anvilhttp.NoQuery, anvilhttp.NoBody]{Path: ArticlePath{Article: in.Path.Article}})
	if err != nil {
		return ArticleView{}, &MediaPublicationError{Publication: publication, cause: err}
	}
	return view, nil
}

// Show loads every slot with the article.
func (s *Service) Show(ctx context.Context, in anvilhttp.Input[ArticlePath, anvilhttp.NoQuery, anvilhttp.NoBody]) (ArticleView, error) {
	article, err := s.find(ctx, in.Path.Article, s.handles.All()...)
	if err != nil {
		return ArticleView{}, err
	}
	return s.present(ctx, article)
}

// List loads the titles, logos and galleries a listing displays.
func (s *Service) List(ctx context.Context, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (ArticleList, error) {
	var list []Article
	if err := s.store.Read(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		list, err = orm.All(ctx, tx, Articles.Query().With(s.handles.Title.Relation(Articles.Title), s.handles.Summary.Relation(Articles.Summary), s.handles.Logo.Relation(Articles.Logo), s.handles.Galleries.Relation(Articles.Galleries), s.handles.SEO.Relation(Articles.SEO)).OrderBy(orm.Asc(Articles.Slug)))
		return err
	}); err != nil {
		return ArticleList{}, err
	}
	result := ArticleList{Items: make([]ArticleView, len(list))}
	for i, article := range list {
		var err error
		if result.Items[i], err = s.present(ctx, article); err != nil {
			return ArticleList{}, err
		}
	}
	return result, nil
}

// Delete removes the article; declared cleanup removes its extension data.
func (s *Service) Delete(ctx context.Context, in anvilhttp.Input[ArticlePath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
	err := s.store.Write(ctx, func(ctx context.Context, tx *database.Tx) error {
		_, err := orm.ForceDelete(ctx, tx, Articles.Table.Query(), Articles.Soft, Articles.Table.Key(), in.Path.Article)
		return err
	})
	return anvilhttp.NoContent{}, notFound(err)
}

func (s *Service) find(ctx context.Context, id model.ID[Article], relations ...orm.Relation[Article]) (Article, error) {
	var article Article
	err := s.store.Read(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		article, err = orm.Require(ctx, tx, Articles.Query().With(relations...).Where(orm.Eq(Articles.Key(), id)))
		return err
	})
	return article, notFound(err)
}

// present maps loaded slots to the response in the request's locale. Reads
// never perform I/O.
func (s *Service) present(ctx context.Context, article Article) (ArticleView, error) {
	view := ArticleView{ID: article.ID, Slug: article.Slug, Galleries: []FileView{}}
	title, err := article.Title.ResolveRequest(ctx)
	if err != nil {
		return ArticleView{}, err
	}
	if resolved, ok := title.Get(); ok {
		view.Title, view.TitleLocale = resolved.Text, resolved.Locale
	}
	summary, err := article.Summary.ResolveRequest(ctx)
	if err != nil {
		return ArticleView{}, err
	}
	if resolved, ok := summary.Get(); ok {
		view.Summary = value.Set(resolved.Text)
	}
	if logo, _ := article.Logo.Get(); logo.IsSet() {
		file, _ := logo.Get()
		view.Logo = value.Set(fileView(file))
	}
	for _, file := range article.Galleries.All() {
		view.Galleries = append(view.Galleries, fileView(file))
	}
	if seo, _ := article.SEO.Get(); seo.IsSet() {
		view.SEO = seo
	}
	return view, nil
}

func fileView(file attachments.File[Article]) FileView {
	info := file.Info()
	_, thumbnail := file.Variant(Thumbnail)
	return FileView{Name: info.OriginalName, MediaType: string(info.MediaType), Width: info.Width, Height: info.Height, Thumbnail: thumbnail}
}

func notFound(err error) error {
	if errors.Is(err, database.NotFound) {
		return anvilhttp.NotFound.WithCause(err)
	}
	return err
}
