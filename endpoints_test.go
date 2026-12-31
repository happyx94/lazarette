// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"net/url"
	"testing"
	"time"
)

func TestNewTeam(t *testing.T) {
	c, s := fake(t, 200, `{"team_id":"t1","team_alias":"eng","max_budget":100,"members_with_roles":[{"user_id":"u1","role":"admin","user_email":null}],"spend":0,"blocked":false,"extra":[1]}`)
	tm, err := c.NewTeam(ctx, &NewTeamRequest{
		TeamParams:       TeamParams{TeamAlias: Ptr("eng"), MaxBudget: Ptr(100.0), BudgetDuration: Ptr("30d")},
		MembersWithRoles: []Member{{UserID: "u1", Role: "admin"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/team/new")
	s.field(t, "team_alias", "eng")
	s.field(t, "budget_duration", "30d")
	s.field(t, "members_with_roles", []map[string]string{{"user_id": "u1", "role": "admin"}})
	s.absent(t, "team_id", "models", "blocked")
	if tm.TeamID != "t1" || len(tm.MembersWithRoles) != 1 || tm.MembersWithRoles[0].Role != "admin" || len(tm.Raw) == 0 {
		t.Fatalf("%+v", tm)
	}
}

func TestUpdateTeam(t *testing.T) {
	c, s := fake(t, 200, `{"team_id":"t1","data":{"team_id":"t1","max_budget":50}}`)
	tm, err := c.UpdateTeam(ctx, &UpdateTeamRequest{TeamID: "t1", TeamParams: TeamParams{MaxBudget: Ptr(50.0)}})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/team/update")
	s.field(t, "team_id", "t1")
	s.field(t, "max_budget", 50)
	s.absent(t, "team_alias")
	if *tm.MaxBudget != 50 {
		t.Fatalf("%+v", tm)
	}
	if _, err := c.UpdateTeam(ctx, &UpdateTeamRequest{}); err == nil {
		t.Fatal("want error")
	}
}

func TestDeleteTeams(t *testing.T) {
	c, s := fake(t, 200, `[{"team_id":"t1"}]`)
	if err := c.DeleteTeams(ctx, "t1", "t2"); err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/team/delete")
	s.field(t, "team_ids", []string{"t1", "t2"})
	if err := c.DeleteTeams(ctx); err == nil {
		t.Fatal("want error")
	}
}

func TestTeamInfo(t *testing.T) {
	c, s := fake(t, 200, `{"team_id":"t1","team_info":{"team_id":"t1","team_alias":"eng"},"keys":[{"token":"h1"}],"team_memberships":[{"user_id":"u1"}]}`)
	ti, err := c.TeamInfo(ctx, "t1")
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/team/info")
	if s.query != "team_id=t1" {
		t.Fatal(s.query)
	}
	if ti.TeamInfo.TeamAlias != "eng" || len(ti.Keys) != 1 || len(ti.TeamMemberships) != 1 {
		t.Fatalf("%+v", ti)
	}
	if _, err := c.TeamInfo(ctx, ""); err == nil {
		t.Fatal("want error")
	}
}

func TestListTeams(t *testing.T) {
	c, s := fake(t, 200, `[{"team_id":"t1"},{"team_id":"t2"}]`)
	ts, err := c.ListTeams(ctx, &ListTeamsOptions{UserID: "u1"})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/team/list")
	if s.query != "user_id=u1" || len(ts) != 2 {
		t.Fatalf("%s %+v", s.query, ts)
	}
}

func TestAddTeamMembers(t *testing.T) {
	c, s := fake(t, 200, `{"team_id":"t1","members_with_roles":[{"user_id":"u2","role":"user"}],"updated_users":[]}`)
	tm, err := c.AddTeamMembers(ctx, &TeamMemberAddRequest{TeamID: "t1", Member: []Member{{UserID: "u2", Role: "user"}}, MaxBudgetInTeam: Ptr(5.0)})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/team/member_add")
	s.field(t, "team_id", "t1")
	s.field(t, "max_budget_in_team", 5)
	s.field(t, "member", []map[string]string{{"user_id": "u2", "role": "user"}})
	s.absent(t, "budget_duration", "allowed_models")
	if len(tm.MembersWithRoles) != 1 {
		t.Fatalf("%+v", tm)
	}
	if _, err := c.AddTeamMembers(ctx, &TeamMemberAddRequest{TeamID: "t1"}); err == nil {
		t.Fatal("want error")
	}
}

func TestRemoveTeamMember(t *testing.T) {
	c, s := fake(t, 200, `{"team_id":"t1"}`)
	if err := c.RemoveTeamMember(ctx, "t1", "u2", ""); err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/team/member_delete")
	s.field(t, "team_id", "t1")
	s.field(t, "user_id", "u2")
	s.absent(t, "user_email")
	if err := c.RemoveTeamMember(ctx, "t1", "", ""); err == nil {
		t.Fatal("want error")
	}
}

func TestNewUser(t *testing.T) {
	c, s := fake(t, 200, `{"user_id":"u1","user_email":"a@example.com","key":"sk-u1","user_role":"internal_user","teams":["t1"],"expires":null}`)
	u, err := c.NewUser(ctx, &NewUserRequest{UserID: Ptr("u1"), UserParams: UserParams{UserEmail: Ptr("a@example.com"), UserRole: Ptr(RoleInternalUser)}, Teams: []string{"t1"}, AutoCreateKey: Ptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/user/new")
	s.field(t, "user_id", "u1")
	s.field(t, "user_role", "internal_user")
	s.field(t, "auto_create_key", false)
	s.field(t, "teams", []string{"t1"})
	s.absent(t, "max_budget")
	if u.UserID != "u1" || u.Key != "sk-u1" {
		t.Fatalf("%+v", u)
	}
}

func TestUpdateUser(t *testing.T) {
	for _, resp := range []string{
		`{"user_id":"u1","data":{"user_id":"u1","max_budget":9}}`,
		`{"user_id":"u1","max_budget":9}`,
	} {
		c, s := fake(t, 200, resp)
		u, err := c.UpdateUser(ctx, &UpdateUserRequest{UserID: Ptr("u1"), UserParams: UserParams{MaxBudget: Ptr(9.0)}})
		if err != nil {
			t.Fatal(err)
		}
		s.want(t, "POST", "/user/update")
		s.field(t, "user_id", "u1")
		s.field(t, "max_budget", 9)
		if u.UserID != "u1" || *u.MaxBudget != 9 {
			t.Fatalf("%s: %+v", resp, u)
		}
	}
	c, _ := fake(t, 200, `{}`)
	if _, err := c.UpdateUser(ctx, &UpdateUserRequest{}); err == nil {
		t.Fatal("want error")
	}
}

func TestDeleteUsers(t *testing.T) {
	c, s := fake(t, 200, `[]`)
	if err := c.DeleteUsers(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/user/delete")
	s.field(t, "user_ids", []string{"u1"})
	if err := c.DeleteUsers(ctx); err == nil {
		t.Fatal("want error")
	}
}

func TestUserInfo(t *testing.T) {
	c, s := fake(t, 200, `{"user_id":"u1","user_info":{"user_id":"u1","spend":2},"keys":[{"token":"h1"}],"teams":[{"team_id":"t1"}]}`)
	ui, err := c.UserInfo(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/user/info")
	if s.query != "user_id=u1" || ui.UserInfo.Spend != 2 || len(ui.Keys) != 1 || len(ui.Teams) != 1 {
		t.Fatalf("%s %+v", s.query, ui)
	}
	if _, err := c.UserInfo(ctx, ""); err == nil {
		t.Fatal("want error")
	}
}

func TestListUsers(t *testing.T) {
	c, s := fake(t, 200, `{"users":[{"user_id":"u1"}],"total":1,"page":1,"page_size":10,"total_pages":1}`)
	l, err := c.ListUsers(ctx, &ListUsersOptions{Page: 1, PageSize: 10, UserIDs: []string{"u1", "u2"}, TeamID: "t1"})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/user/list")
	q, _ := url.ParseQuery(s.query)
	if q.Get("user_ids") != "u1,u2" || q.Get("team") != "t1" || q.Get("page_size") != "10" || q.Has("role") {
		t.Fatal(s.query)
	}
	if l.Total != 1 || len(l.Users) != 1 {
		t.Fatalf("%+v", l)
	}
}

func TestAddModel(t *testing.T) {
	c, s := fake(t, 200, `{"model_id":"m-1","model_name":"fake","litellm_params":"{\"model\":\"openai/fake\"}","model_info":{"id":"m-1"},"created_by":"admin"}`)
	m, err := c.AddModel(ctx, &ModelRequest{ModelName: "fake", LiteLLMParams: Object{"model": "openai/fake"}, ModelInfo: Object{"id": "m-1"}})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/model/new")
	s.field(t, "model_name", "fake")
	s.field(t, "litellm_params", map[string]string{"model": "openai/fake"})
	if m.ModelID != "m-1" || m.LiteLLMParams["model"] != "openai/fake" {
		t.Fatalf("%+v", m)
	}
	if _, err := c.AddModel(ctx, &ModelRequest{}); err == nil {
		t.Fatal("want error")
	}
}

func TestModelInfo(t *testing.T) {
	c, s := fake(t, 200, `{"data":[{"model_name":"fake","litellm_params":{"model":"openai/fake"},"model_info":{"id":"m-1","db_model":true}}]}`)
	ds, err := c.ModelInfo(ctx, "m-1")
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/model/info")
	if s.query != "litellm_model_id=m-1" || len(ds) != 1 || ds[0].ID() != "m-1" {
		t.Fatalf("%s %+v", s.query, ds)
	}
}

func TestDeleteModel(t *testing.T) {
	c, s := fake(t, 200, `{"message":"Model: m-1 deleted successfully"}`)
	if err := c.DeleteModel(ctx, "m-1"); err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/model/delete")
	s.field(t, "id", "m-1")
	if err := c.DeleteModel(ctx, ""); err == nil {
		t.Fatal("want error")
	}
}

func TestListModels(t *testing.T) {
	c, s := fake(t, 200, `{"data":[{"id":"fake","object":"model","created":1677610602,"owned_by":"openai"}],"object":"list"}`)
	ms, err := c.ListModels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/v1/models")
	if len(ms) != 1 || ms[0].ID != "fake" || ms[0].OwnedBy != "openai" {
		t.Fatalf("%+v", ms)
	}
}

func TestBudgets(t *testing.T) {
	row := `{"budget_id":"b1","max_budget":5,"budget_duration":"1d","tpm_limit":100,"created_at":"2026-01-01T00:00:00Z"}`
	c, s := fake(t, 200, row)
	b, err := c.NewBudget(ctx, &BudgetRequest{BudgetID: Ptr("b1"), MaxBudget: Ptr(5.0), BudgetDuration: Ptr("1d")})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/budget/new")
	s.field(t, "budget_id", "b1")
	s.absent(t, "soft_budget", "rpm_limit")
	if b.BudgetID != "b1" || *b.TPMLimit != 100 || b.CreatedAt.Year() != 2026 {
		t.Fatalf("%+v", b)
	}

	c, s = fake(t, 200, row)
	if _, err := c.UpdateBudget(ctx, &BudgetRequest{BudgetID: Ptr("b1"), RPMLimit: Ptr(int64(7))}); err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/budget/update")
	s.field(t, "rpm_limit", 7)
	if _, err := c.UpdateBudget(ctx, &BudgetRequest{}); err == nil {
		t.Fatal("want error")
	}

	c, s = fake(t, 200, row)
	if err := c.DeleteBudget(ctx, "b1"); err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/budget/delete")
	s.field(t, "id", "b1")

	c, s = fake(t, 200, "["+row+"]")
	bs, err := c.BudgetInfo(ctx, "b1")
	if err != nil || len(bs) != 1 {
		t.Fatal(err, bs)
	}
	s.want(t, "POST", "/budget/info")
	s.field(t, "budgets", []string{"b1"})

	c, s = fake(t, 200, "["+row+","+row+"]")
	bs, err = c.ListBudgets(ctx)
	if err != nil || len(bs) != 2 {
		t.Fatal(err, bs)
	}
	s.want(t, "GET", "/budget/list")
}

func TestSpendLogs(t *testing.T) {
	c, s := fake(t, 200, `{"data":[{"request_id":"r1","call_type":"acompletion","api_key":"h1","spend":0.01,"total_tokens":30,"startTime":"2026-01-01T00:00:01Z","model":"fake","metadata":"{\"status\":\"success\"}"}],"total":1,"page":1,"page_size":50,"total_pages":1}`)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p, err := c.SpendLogs(ctx, &SpendLogsOptions{Start: start, End: start.Add(24 * time.Hour), TeamID: "t1", PageSize: 50})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/spend/logs/v2")
	q, _ := url.ParseQuery(s.query)
	if q.Get("start_date") != "2026-01-01 00:00:00" || q.Get("end_date") != "2026-01-02 00:00:00" || q.Get("team_id") != "t1" || q.Get("page_size") != "50" {
		t.Fatal(s.query)
	}
	if p.Total != 1 || p.Data[0].RequestID != "r1" || p.Data[0].Metadata["status"] != "success" || p.Data[0].TotalTokens != 30 {
		t.Fatalf("%+v", p)
	}
	if _, err := c.SpendLogs(ctx, &SpendLogsOptions{}); err == nil {
		t.Fatal("want error")
	}
}

func TestSpendReports(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	c, s := fake(t, 200, `[{"api_key":"h1","total_cost":1.5}]`)
	rows, err := c.TeamSpendReport(ctx, start, end, "t1")
	if err != nil || len(rows) != 1 {
		t.Fatal(err, rows)
	}
	s.want(t, "GET", "/team/spend/report")
	q, _ := url.ParseQuery(s.query)
	if q.Get("start_date") != "2026-01-01" || q.Get("end_date") != "2026-01-31" || q.Get("team_id") != "t1" {
		t.Fatal(s.query)
	}

	c, s = fake(t, 200, `[]`)
	if _, err := c.UserSpendReport(ctx, start, end, "u1"); err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/user/spend/report")
	q, _ = url.ParseQuery(s.query)
	if q.Get("internal_user_id") != "u1" {
		t.Fatal(s.query)
	}
	if _, err := c.UserSpendReport(ctx, time.Time{}, end, ""); err == nil {
		t.Fatal("want error")
	}
}

func TestCalculateSpend(t *testing.T) {
	c, s := fake(t, 200, `{"cost":0.0042}`)
	cost, err := c.CalculateSpend(ctx, "fake", []map[string]any{{"role": "user", "content": "hi"}})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/spend/calculate")
	s.field(t, "model", "fake")
	if cost != 0.0042 {
		t.Fatal(cost)
	}
	if _, err := c.CalculateSpend(ctx, "", nil); err == nil {
		t.Fatal("want error")
	}
}

func TestHealth(t *testing.T) {
	c, s := fake(t, 200, `"I'm alive!"`)
	msg, err := c.Liveliness(ctx)
	if err != nil || msg != "I'm alive!" {
		t.Fatal(err, msg)
	}
	s.want(t, "GET", "/health/liveliness")

	c, _ = fake(t, 200, `{"status":"shutting_down"}`)
	if msg, _ := c.Liveliness(ctx); msg != "shutting_down" {
		t.Fatal(msg)
	}

	c, s = fake(t, 200, `{"status":"healthy","db":"connected","cache":null,"litellm_version":"1.115.1","success_callbacks":[],"log_level":"WARNING"}`)
	r, err := c.Readiness(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/health/readiness")
	if r.Status != "healthy" || r.DB != "connected" || r.LiteLLMVersion != "1.115.1" || len(r.Raw) == 0 {
		t.Fatalf("%+v", r)
	}

	c, _ = fake(t, 503, `{"status":"healthy","db":"Not connected"}`)
	if _, err := c.Readiness(ctx); err == nil {
		t.Fatal("503 should be an error")
	}
}
