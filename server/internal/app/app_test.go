package app_test

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/app"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
)

// startAPI поднимает gRPC-сервер и REST-gateway в процессе и возвращает базовый URL REST.
func startAPI(t *testing.T, store *catalog.Store) string {
	t.Helper()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	grpcServer := app.NewGRPCServer(store)
	go func() { _ = grpcServer.Serve(lis) }()
	t.Cleanup(grpcServer.Stop)

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	handler, err := app.NewGateway(context.Background(), conn)
	if err != nil {
		t.Fatalf("gateway: %v", err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	return srv.URL
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, string(body)
}

func TestHealth(t *testing.T) {
	base := startAPI(t, newStore(t))

	status, body := get(t, base+"/api/health")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if body != `{"status":"ok"}` {
		t.Fatalf("body = %s, want {\"status\":\"ok\"}", body)
	}
}

var testOwner = catalog.Owner{Name: "Анна Смирнова", Bio: "Консультирую по Go"}

func newStore(t *testing.T, types ...catalog.MeetingType) *catalog.Store {
	t.Helper()

	return newStoreWithOwner(t, testOwner, types...)
}

func newStoreWithOwner(t *testing.T, owner catalog.Owner, types ...catalog.MeetingType) *catalog.Store {
	t.Helper()

	store, err := catalog.NewStore(owner, types)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return store
}

func TestListMeetingTypes(t *testing.T) {
	base := startAPI(t, newStore(t,
		catalog.MeetingType{
			ID: "33333333-3333-4333-8333-333333333333", Slug: "razbor-proekta",
			Name: "Разбор проекта", Description: "Час на ваш код", DurationMinutes: 60,
		},
		catalog.MeetingType{
			ID: "22222222-2222-4222-8222-222222222222", Slug: "konsultaciya",
			Name: "Консультация", Description: "Ответы на вопросы", DurationMinutes: 30,
		},
		catalog.MeetingType{
			ID: "11111111-1111-4111-8111-111111111111", Slug: "vstrecha",
			Name: "Встреча", Description: "", DurationMinutes: 30,
		},
	))

	status, body := get(t, base+"/api/meeting-types")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", status, body)
	}
	want := `{"meetingTypes":[` +
		`{"id":"11111111-1111-4111-8111-111111111111","slug":"vstrecha","name":"Встреча","description":"","durationMinutes":30},` +
		`{"id":"22222222-2222-4222-8222-222222222222","slug":"konsultaciya","name":"Консультация","description":"Ответы на вопросы","durationMinutes":30},` +
		`{"id":"33333333-3333-4333-8333-333333333333","slug":"razbor-proekta","name":"Разбор проекта","description":"Час на ваш код","durationMinutes":60}` +
		`]}`
	assertJSONEqual(t, body, want)
}

func TestListMeetingTypesEmpty(t *testing.T) {
	base := startAPI(t, newStore(t))

	status, body := get(t, base+"/api/meeting-types")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", status, body)
	}
	assertJSONEqual(t, body, `{"meetingTypes":[]}`)
}

func TestGetOwner(t *testing.T) {
	base := startAPI(t, newStore(t))

	status, body := get(t, base+"/api/owner")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", status, body)
	}
	assertJSONEqual(t, body, `{"name":"Анна Смирнова","bio":"Консультирую по Go"}`)
}

func TestGetOwnerWithoutBio(t *testing.T) {
	base := startAPI(t, newStoreWithOwner(t, catalog.Owner{Name: "Анна Смирнова"}))

	status, body := get(t, base+"/api/owner")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", status, body)
	}
	assertJSONEqual(t, body, `{"name":"Анна Смирнова"}`)
}

func assertJSONEqual(t *testing.T, got, want string) {
	t.Helper()

	var gotValue, wantValue any
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("response is not JSON: %v; body = %s", err, got)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("want is not JSON: %v", err)
	}
	gotNorm, _ := json.Marshal(gotValue)
	wantNorm, _ := json.Marshal(wantValue)
	if string(gotNorm) != string(wantNorm) {
		t.Fatalf("body =\n%s\nwant\n%s", gotNorm, wantNorm)
	}
}
