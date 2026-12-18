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
	"github.com/galkin24/ai-for-developers-project-386/server/internal/owner"
)

var testOwner = owner.Owner{Name: "Анна Смирнова", Bio: "Консультирую по Go"}

// startAPI поднимает gRPC-сервер и REST-gateway в процессе и возвращает базовый URL REST.
func startAPI(t *testing.T, meetingTypes []catalog.MeetingType, profile owner.Owner) string {
	t.Helper()

	catalogStore, err := catalog.NewStore(meetingTypes)
	if err != nil {
		t.Fatalf("catalog.NewStore: %v", err)
	}
	ownerService, err := owner.NewService(profile)
	if err != nil {
		t.Fatalf("owner.NewService: %v", err)
	}
	return serve(t, catalogStore, ownerService)
}

func serve(t *testing.T, catalogStore *catalog.Store, ownerService *owner.Service) string {
	t.Helper()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	grpcServer := app.NewGRPCServer(catalogStore, ownerService)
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

// getJSON делает GET, требует 200 и сравнивает тело с want как JSON.
func getJSON(t *testing.T, url, want string) {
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
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200; body = %s", url, resp.StatusCode, body)
	}

	var gotValue, wantValue any
	if err := json.Unmarshal(body, &gotValue); err != nil {
		t.Fatalf("response is not JSON: %v; body = %s", err, body)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("want is not JSON: %v", err)
	}
	gotNorm, _ := json.Marshal(gotValue)
	wantNorm, _ := json.Marshal(wantValue)
	if string(gotNorm) != string(wantNorm) {
		t.Fatalf("GET %s: body =\n%s\nwant\n%s", url, gotNorm, wantNorm)
	}
}

func TestHealth(t *testing.T) {
	base := startAPI(t, nil, testOwner)

	getJSON(t, base+"/api/health", `{"status":"ok"}`)
}

func TestListMeetingTypes(t *testing.T) {
	base := startAPI(t, []catalog.MeetingType{
		{
			ID: "33333333-3333-4333-8333-333333333333", Slug: "razbor-proekta",
			Name: "Разбор проекта", Description: "Час на ваш код", DurationMinutes: 60,
		},
		{
			ID: "22222222-2222-4222-8222-222222222222", Slug: "konsultaciya",
			Name: "Консультация", Description: "Ответы на вопросы", DurationMinutes: 30,
		},
		{
			ID: "11111111-1111-4111-8111-111111111111", Slug: "vstrecha",
			Name: "Встреча", Description: "", DurationMinutes: 30,
		},
	}, testOwner)

	getJSON(t, base+"/api/meeting-types", `{"meetingTypes":[`+
		`{"id":"11111111-1111-4111-8111-111111111111","slug":"vstrecha","name":"Встреча","description":"","durationMinutes":30},`+
		`{"id":"22222222-2222-4222-8222-222222222222","slug":"konsultaciya","name":"Консультация","description":"Ответы на вопросы","durationMinutes":30},`+
		`{"id":"33333333-3333-4333-8333-333333333333","slug":"razbor-proekta","name":"Разбор проекта","description":"Час на ваш код","durationMinutes":60}`+
		`]}`)
}

func TestListMeetingTypesEmpty(t *testing.T) {
	base := startAPI(t, nil, testOwner)

	getJSON(t, base+"/api/meeting-types", `{"meetingTypes":[]}`)
}

func TestGetOwner(t *testing.T) {
	base := startAPI(t, nil, testOwner)

	getJSON(t, base+"/api/owner", `{"name":"Анна Смирнова","bio":"Консультирую по Go"}`)
}

func TestGetOwnerWithoutBio(t *testing.T) {
	base := startAPI(t, nil, owner.Owner{Name: "Анна Смирнова"})

	getJSON(t, base+"/api/owner", `{"name":"Анна Смирнова"}`)
}

// TestSeedData проверяет начальные данные так, как их видит Гость сразу после запуска сервера.
func TestSeedData(t *testing.T) {
	catalogStore, err := catalog.SeedStore()
	if err != nil {
		t.Fatalf("catalog.SeedStore: %v", err)
	}
	ownerService, err := owner.NewService(owner.Seed)
	if err != nil {
		t.Fatalf("owner.NewService(Seed): %v", err)
	}
	base := serve(t, catalogStore, ownerService)

	getJSON(t, base+"/api/meeting-types", `{"meetingTypes":[`+
		`{"id":"0b6f3a52-6c1e-4d2a-9f0e-6a1d2c3b4e51","slug":"znakomstvo","name":"Знакомство",`+
		`"description":"Короткий звонок, чтобы познакомиться и понять, чем я могу помочь.","durationMinutes":15},`+
		`{"id":"5d2c8e71-3a4b-4f6c-8e9d-1b2a3c4d5e62","slug":"konsultaciya","name":"Консультация",`+
		`"description":"Разберём ваш вопрос и наметим, что делать дальше.","durationMinutes":30},`+
		`{"id":"9a7e4f13-8b2c-4d5e-a6f7-2c3d4e5f6a73","slug":"razbor-proekta","name":"Разбор проекта",`+
		`"description":"Подробно пройдёмся по вашему проекту: архитектура, код, планы.","durationMinutes":60}`+
		`]}`)
	getJSON(t, base+"/api/owner",
		`{"name":"Галкин Алексей","bio":"Разработчик. Помогаю с архитектурой, кодом и карьерой в IT."}`)
}
