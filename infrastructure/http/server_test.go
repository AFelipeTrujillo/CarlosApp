package httpserver

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"carlosapp/infrastructure/auth"
	"carlosapp/infrastructure/db"
	"carlosapp/infrastructure/markdown"
	"carlosapp/services"
)

type testApp struct {
	server *httptest.Server
}

func startTestApp(t *testing.T) *testApp {
	t.Helper()
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "blog.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := db.ApplySchema(sqlDB); err != nil {
		t.Fatalf("ApplySchema: %v", err)
	}

	store, err := auth.NewCookieStore("http-test-secret")
	if err != nil {
		t.Fatalf("NewCookieStore: %v", err)
	}
	authService := services.NewAuthService(db.NewUserRepo(sqlDB), store, auth.Hasher{})
	if err := authService.SeedUsers(t.Context(), "ana", "family-pass", "luis", "admin-pass"); err != nil {
		t.Fatalf("SeedUsers: %v", err)
	}
	handlers, err := NewHandlers(authService, services.NewPostService(db.NewPostRepo(sqlDB)), markdown.NewRenderer())
	if err != nil {
		t.Fatalf("NewHandlers: %v", err)
	}
	srv := httptest.NewServer(NewServer(handlers, authService).Handler())
	t.Cleanup(srv.Close)
	return &testApp{server: srv}
}

func (a *testApp) client(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	return &http.Client{
		Jar: jar,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func login(t *testing.T, client *http.Client, base, username, password string) {
	t.Helper()
	resp, err := client.PostForm(base+"/login", url.Values{
		"username": {username},
		"password": {password},
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login status = %d", resp.StatusCode)
	}
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(body)
}

func TestUnauthenticatedVisitorDoesNotReceivePostContent(t *testing.T) {
	app := startTestApp(t)
	client := app.client(t)

	ana := app.client(t)
	login(t, ana, app.server.URL, "ana", "family-pass")
	resp, err := ana.PostForm(app.server.URL+"/posts", url.Values{
		"title":      {"Secreto familiar"},
		"body":       {"Cuerpo visible solo con sesion"},
		"visibility": {"family"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	resp.Body.Close()

	for _, path := range []string{"/", "/posts/secreto-familiar"} {
		resp, err := client.Get(app.server.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body := readBody(t, resp)
		if resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("GET %s status = %d, want redirect", path, resp.StatusCode)
		}
		if strings.Contains(body, "Secreto familiar") || strings.Contains(body, "Cuerpo visible solo con sesion") {
			t.Fatalf("unauthenticated response leaked post content: %s", body)
		}
	}
}

func TestAuthenticatedUserCreatesPostAndSeesItInFeed(t *testing.T) {
	app := startTestApp(t)
	client := app.client(t)
	login(t, client, app.server.URL, "ana", "family-pass")

	resp, err := client.PostForm(app.server.URL+"/posts", url.Values{
		"title": {"Comida del domingo"},
		"body":  {"Hoy hubo paella."},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("create status = %d", resp.StatusCode)
	}

	feed, err := client.Get(app.server.URL + "/")
	if err != nil {
		t.Fatalf("feed: %v", err)
	}
	body := readBody(t, feed)
	if feed.StatusCode != http.StatusOK {
		t.Fatalf("feed status = %d", feed.StatusCode)
	}
	if !strings.Contains(body, "Comida del domingo") {
		t.Fatalf("feed missing created post: %s", body)
	}
}

func TestHTTPVisibilityRules(t *testing.T) {
	app := startTestApp(t)
	ana := app.client(t)
	luis := app.client(t)
	login(t, ana, app.server.URL, "ana", "family-pass")
	login(t, luis, app.server.URL, "luis", "admin-pass")

	resp, err := ana.PostForm(app.server.URL+"/posts", url.Values{
		"title": {"Foto familiar"}, "body": {"Todos pueden leer esto"}, "visibility": {"family"},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp, err = ana.PostForm(app.server.URL+"/posts", url.Values{
		"title": {"Diario de Ana"}, "body": {"Solo Ana lee esto"}, "visibility": {"private"},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	feed, err := luis.Get(app.server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, feed)
	if !strings.Contains(body, "Foto familiar") {
		t.Fatalf("admin/family member should see family post: %s", body)
	}
	if strings.Contains(body, "Diario de Ana") {
		t.Fatalf("feed leaked private title: %s", body)
	}

	familyDetail, err := luis.Get(app.server.URL + "/posts/foto-familiar")
	if err != nil {
		t.Fatal(err)
	}
	familyBody := readBody(t, familyDetail)
	if familyDetail.StatusCode != http.StatusOK || !strings.Contains(familyBody, "Todos pueden leer esto") {
		t.Fatalf("family detail failed: %d %s", familyDetail.StatusCode, familyBody)
	}

	privateDetail, err := luis.Get(app.server.URL + "/posts/diario-de-ana")
	if err != nil {
		t.Fatal(err)
	}
	privateBody := readBody(t, privateDetail)
	missing, err := luis.Get(app.server.URL + "/posts/no-existe")
	if err != nil {
		t.Fatal(err)
	}
	missingBody := readBody(t, missing)
	if privateDetail.StatusCode != missing.StatusCode || privateDetail.StatusCode != http.StatusNotFound {
		t.Fatalf("private status %d missing status %d", privateDetail.StatusCode, missing.StatusCode)
	}
	if privateBody != missingBody {
		t.Fatalf("private and missing responses differ:\n%s\n%s", privateBody, missingBody)
	}
	if strings.Contains(privateBody, "Diario de Ana") || strings.Contains(privateBody, "Solo Ana lee esto") {
		t.Fatalf("private detail leaked content: %s", privateBody)
	}

	authorDetail, err := ana.Get(app.server.URL + "/posts/diario-de-ana")
	if err != nil {
		t.Fatal(err)
	}
	authorBody := readBody(t, authorDetail)
	if authorDetail.StatusCode != http.StatusOK || !strings.Contains(authorBody, "Solo Ana lee esto") {
		t.Fatalf("author should read private post: %d %s", authorDetail.StatusCode, authorBody)
	}
}

func TestOnlyAuthorCanChangeVisibilityOrDeleteAndXSSIsSanitized(t *testing.T) {
	app := startTestApp(t)
	ana := app.client(t)
	luis := app.client(t)
	login(t, ana, app.server.URL, "ana", "family-pass")
	login(t, luis, app.server.URL, "luis", "admin-pass")

	resp, err := ana.PostForm(app.server.URL+"/posts", url.Values{
		"title":      {"Nota"},
		"body":       {"Texto <script>alert(1)</script> <img src=x onerror=alert(1)>"},
		"visibility": {"family"},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	detail, err := luis.Get(app.server.URL + "/posts/nota")
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, detail)
	lower := strings.ToLower(body)
	if strings.Contains(lower, "<script") || strings.Contains(lower, "onerror") {
		t.Fatalf("detail html still contains xss payload: %s", body)
	}

	edit, err := luis.PostForm(app.server.URL+"/posts/nota", url.Values{
		"title": {"Nota"}, "body": {"cambiado"}, "visibility": {"private"},
	})
	if err != nil {
		t.Fatal(err)
	}
	editBody := readBody(t, edit)
	if edit.StatusCode != http.StatusForbidden {
		t.Fatalf("non-author edit status = %d body %s", edit.StatusCode, editBody)
	}

	del, err := luis.PostForm(app.server.URL+"/posts/nota/delete", url.Values{})
	if err != nil {
		t.Fatal(err)
	}
	del.Body.Close()
	if del.StatusCode != http.StatusForbidden {
		t.Fatalf("non-author delete status = %d", del.StatusCode)
	}

	change, err := ana.PostForm(app.server.URL+"/posts/nota", url.Values{
		"title": {"Nota"}, "body": {"Texto visible"}, "visibility": {"private"},
	})
	if err != nil {
		t.Fatal(err)
	}
	change.Body.Close()

	hidden, err := luis.Get(app.server.URL + "/posts/nota")
	if err != nil {
		t.Fatal(err)
	}
	hidden.Body.Close()
	if hidden.StatusCode != http.StatusNotFound {
		t.Fatalf("after private change, other user status = %d", hidden.StatusCode)
	}

	deleteOwn, err := ana.PostForm(app.server.URL+"/posts/nota/delete", url.Values{})
	if err != nil {
		t.Fatal(err)
	}
	deleteOwn.Body.Close()
	if deleteOwn.StatusCode != http.StatusSeeOther {
		t.Fatalf("author delete status = %d", deleteOwn.StatusCode)
	}
}

func TestDeleteConfirmationRequiresAuthorAndHidesPrivatePosts(t *testing.T) {
	app := startTestApp(t)
	ana := app.client(t)
	luis := app.client(t)
	guest := app.client(t)
	login(t, ana, app.server.URL, "ana", "family-pass")
	login(t, luis, app.server.URL, "luis", "admin-pass")

	resp, err := ana.PostForm(app.server.URL+"/posts", url.Values{
		"title": {"Foto familiar"}, "body": {"Todos pueden leer esto"}, "visibility": {"family"},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp, err = ana.PostForm(app.server.URL+"/posts", url.Values{
		"title": {"Diario de Ana"}, "body": {"Solo Ana lee esto"}, "visibility": {"private"},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	guestConfirm, err := guest.Get(app.server.URL + "/posts/foto-familiar/delete")
	if err != nil {
		t.Fatal(err)
	}
	guestBody := readBody(t, guestConfirm)
	if guestConfirm.StatusCode != http.StatusSeeOther {
		t.Fatalf("unauthenticated confirm status = %d", guestConfirm.StatusCode)
	}
	if strings.Contains(guestBody, "Foto familiar") {
		t.Fatalf("unauthenticated confirm leaked title: %s", guestBody)
	}

	authorConfirm, err := ana.Get(app.server.URL + "/posts/foto-familiar/delete")
	if err != nil {
		t.Fatal(err)
	}
	authorConfirmBody := readBody(t, authorConfirm)
	if authorConfirm.StatusCode != http.StatusOK {
		t.Fatalf("author confirm status = %d", authorConfirm.StatusCode)
	}
	if !strings.Contains(authorConfirmBody, "¿Borrar este post?") || !strings.Contains(authorConfirmBody, "Foto familiar") {
		t.Fatalf("author confirm page missing copy: %s", authorConfirmBody)
	}
	if !strings.Contains(authorConfirmBody, `method="post" action="/posts/foto-familiar/delete"`) {
		t.Fatalf("confirm page missing delete POST: %s", authorConfirmBody)
	}
	if !strings.Contains(authorConfirmBody, `href="/posts/foto-familiar"`) {
		t.Fatalf("confirm page missing cancel link: %s", authorConfirmBody)
	}

	cancel, err := ana.Get(app.server.URL + "/posts/foto-familiar")
	if err != nil {
		t.Fatal(err)
	}
	cancelBody := readBody(t, cancel)
	if cancel.StatusCode != http.StatusOK || !strings.Contains(cancelBody, "Todos pueden leer esto") {
		t.Fatalf("cancel should keep the post: %d %s", cancel.StatusCode, cancelBody)
	}

	otherFamily, err := luis.Get(app.server.URL + "/posts/foto-familiar/delete")
	if err != nil {
		t.Fatal(err)
	}
	otherFamilyBody := readBody(t, otherFamily)
	if otherFamily.StatusCode != http.StatusForbidden {
		t.Fatalf("non-author family confirm status = %d body %s", otherFamily.StatusCode, otherFamilyBody)
	}

	stillThere, err := ana.Get(app.server.URL + "/posts/foto-familiar")
	if err != nil {
		t.Fatal(err)
	}
	stillThere.Body.Close()
	if stillThere.StatusCode != http.StatusOK {
		t.Fatalf("family post disappeared after rejected confirm: %d", stillThere.StatusCode)
	}

	privateConfirm, err := luis.Get(app.server.URL + "/posts/diario-de-ana/delete")
	if err != nil {
		t.Fatal(err)
	}
	privateBody := readBody(t, privateConfirm)
	missing, err := luis.Get(app.server.URL + "/posts/no-existe/delete")
	if err != nil {
		t.Fatal(err)
	}
	missingBody := readBody(t, missing)
	if privateConfirm.StatusCode != missing.StatusCode || privateConfirm.StatusCode != http.StatusNotFound {
		t.Fatalf("private confirm status %d missing status %d", privateConfirm.StatusCode, missing.StatusCode)
	}
	if privateBody != missingBody {
		t.Fatalf("private and missing confirm responses differ:\n%s\n%s", privateBody, missingBody)
	}
	if strings.Contains(privateBody, "Diario de Ana") || strings.Contains(privateBody, "Solo Ana lee esto") {
		t.Fatalf("private confirm leaked content: %s", privateBody)
	}

	deleteOwn, err := ana.PostForm(app.server.URL+"/posts/foto-familiar/delete", url.Values{})
	if err != nil {
		t.Fatal(err)
	}
	deleteOwn.Body.Close()
	if deleteOwn.StatusCode != http.StatusSeeOther {
		t.Fatalf("author delete status = %d", deleteOwn.StatusCode)
	}
	gone, err := ana.Get(app.server.URL + "/posts/foto-familiar")
	if err != nil {
		t.Fatal(err)
	}
	gone.Body.Close()
	if gone.StatusCode != http.StatusNotFound {
		t.Fatalf("confirmed delete left post visible: %d", gone.StatusCode)
	}
}

func TestAuthenticatedUserCreatesTaggedPostAndSeesHashtags(t *testing.T) {
	app := startTestApp(t)
	client := app.client(t)
	login(t, client, app.server.URL, "ana", "family-pass")

	resp, err := client.PostForm(app.server.URL+"/posts", url.Values{
		"title":      {"Viaje a Berlin"},
		"body":       {"Llegamos de noche."},
		"visibility": {"family"},
		"tags":       {"viajes, 2026, berlin"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("create status = %d", resp.StatusCode)
	}

	detail, err := client.Get(app.server.URL + "/posts/viaje-a-berlin")
	if err != nil {
		t.Fatal(err)
	}
	detailBody := readBody(t, detail)
	if detail.StatusCode != http.StatusOK {
		t.Fatalf("detail status = %d", detail.StatusCode)
	}
	if !strings.Contains(detailBody, `#berlin`) || !strings.Contains(detailBody, `href="/tags/berlin"`) {
		t.Fatalf("detail missing berlin hashtag: %s", detailBody)
	}
	if !strings.Contains(detailBody, `#viajes`) || !strings.Contains(detailBody, `href="/tags/viajes"`) {
		t.Fatalf("detail missing viajes hashtag: %s", detailBody)
	}

	feed, err := client.Get(app.server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	feedBody := readBody(t, feed)
	if !strings.Contains(feedBody, `#berlin`) || !strings.Contains(feedBody, `href="/tags/berlin"`) {
		t.Fatalf("feed missing berlin hashtag: %s", feedBody)
	}

	tagPage, err := client.Get(app.server.URL + "/tags/berlin")
	if err != nil {
		t.Fatal(err)
	}
	tagBody := readBody(t, tagPage)
	if tagPage.StatusCode != http.StatusOK || !strings.Contains(tagBody, "Viaje a Berlin") {
		t.Fatalf("tag page failed: %d %s", tagPage.StatusCode, tagBody)
	}
}

func TestTagPageHidesMissingAndPrivateOnlyTags(t *testing.T) {
	app := startTestApp(t)
	ana := app.client(t)
	luis := app.client(t)
	login(t, ana, app.server.URL, "ana", "family-pass")
	login(t, luis, app.server.URL, "luis", "admin-pass")

	resp, err := ana.PostForm(app.server.URL+"/posts", url.Values{
		"title": {"Diario de Ana"}, "body": {"Solo Ana lee esto"}, "visibility": {"private"}, "tags": {"salud"},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	missing, err := luis.Get(app.server.URL + "/tags/no-existe")
	if err != nil {
		t.Fatal(err)
	}
	missingBody := readBody(t, missing)
	privateOnly, err := luis.Get(app.server.URL + "/tags/salud")
	if err != nil {
		t.Fatal(err)
	}
	privateBody := readBody(t, privateOnly)
	if missing.StatusCode != http.StatusNotFound || privateOnly.StatusCode != missing.StatusCode {
		t.Fatalf("missing status %d private-only status %d", missing.StatusCode, privateOnly.StatusCode)
	}
	if privateBody != missingBody {
		t.Fatalf("private-only and missing tag responses differ:\n%s\n%s", privateBody, missingBody)
	}
	if strings.Contains(privateBody, "Diario de Ana") || strings.Contains(privateBody, "salud") {
		t.Fatalf("private-only tag leaked content: %s", privateBody)
	}

	authorPage, err := ana.Get(app.server.URL + "/tags/salud")
	if err != nil {
		t.Fatal(err)
	}
	authorBody := readBody(t, authorPage)
	if authorPage.StatusCode != http.StatusOK || !strings.Contains(authorBody, "Diario de Ana") {
		t.Fatalf("author should see private tagged post: %d %s", authorPage.StatusCode, authorBody)
	}
}

func TestTagPageAuthNormalizationAndXSS(t *testing.T) {
	app := startTestApp(t)
	guest := app.client(t)
	ana := app.client(t)
	login(t, ana, app.server.URL, "ana", "family-pass")

	resp, err := ana.PostForm(app.server.URL+"/posts", url.Values{
		"title": {"Nota"}, "body": {"Texto visible"}, "visibility": {"family"},
		"tags": {`berlin, <script>alert(1)</script>, <img src=x onerror=alert(1)>`},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	guestPage, err := guest.Get(app.server.URL + "/tags/berlin")
	if err != nil {
		t.Fatal(err)
	}
	guestBody := readBody(t, guestPage)
	if guestPage.StatusCode != http.StatusSeeOther {
		t.Fatalf("unauthenticated tag status = %d", guestPage.StatusCode)
	}
	if strings.Contains(guestBody, "Nota") || strings.Contains(strings.ToLower(guestBody), "berlin") {
		t.Fatalf("unauthenticated tag page leaked content: %s", guestBody)
	}

	canonical, err := ana.Get(app.server.URL + "/tags/berlin")
	if err != nil {
		t.Fatal(err)
	}
	canonicalBody := readBody(t, canonical)
	mixed, err := ana.Get(app.server.URL + "/tags/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	mixedBody := readBody(t, mixed)
	if canonical.StatusCode != http.StatusOK || mixed.StatusCode != http.StatusOK {
		t.Fatalf("tag status canonical=%d mixed=%d", canonical.StatusCode, mixed.StatusCode)
	}
	if !strings.Contains(canonicalBody, "Nota") || !strings.Contains(mixedBody, "Nota") {
		t.Fatalf("normalized tag pages missing post:\n%s\n%s", canonicalBody, mixedBody)
	}

	detail, err := ana.Get(app.server.URL + "/posts/nota")
	if err != nil {
		t.Fatal(err)
	}
	detailBody := readBody(t, detail)
	lower := strings.ToLower(detailBody)
	if strings.Contains(lower, "<script") || strings.Contains(lower, "<img") || strings.Contains(lower, "onerror=") {
		t.Fatalf("tag html still contains xss payload: %s", detailBody)
	}
	if !strings.Contains(detailBody, `#berlin`) {
		t.Fatalf("normalized tag missing from detail: %s", detailBody)
	}
}
