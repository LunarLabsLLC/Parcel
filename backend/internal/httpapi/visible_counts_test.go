package httpapi_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func TestCountsLeaveOutHiddenProjects(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	other := owner.secondProject()
	shipper, reader := owner.customRole("Shipper", authz.ProjectRead), owner.customRole("Reader", authz.MemberRead)
	rita, vera := owner.newcomer("rita", authz.MemberRead), owner.join("vera", "viewer")
	watcher := owner.serviceAccount("watcher", reader)
	_, token := owner.serviceKey(watcher, authz.Set{authz.OrgRead, authz.MemberRead}, nil)
	robot := in.keyClient(token)
	crew, account := owner.team("Crew"), owner.serviceAccount("deploy", owner.role("viewer"))
	give := func(project tenant) {
		for holder, id := range map[string]string{"team": crew, "service_account": account, "member": vera.userID} {
			project.want(201, "POST", project.within("/projects/"+project.project+"/access"), object{"holder": object{"type": holder, "id": id}, "role_id": shipper})
		}
	}
	counts := func(who *client) string {
		t.Helper()
		team, robots := who.want(200, "GET", owner.within("/teams"), nil), who.want(200, "GET", owner.within("/service-accounts"), nil)
		roles := who.want(200, "GET", owner.within("/roles"), nil)
		role, listed := slices.Index(roles.items("data", "id"), shipper), slices.Index(robots.items("data", "id"), account)
		one, single := who.want(200, "GET", owner.within("/teams/"+crew), nil), who.want(200, "GET", owner.within("/service-accounts/"+account), nil)
		if team.value("data.0.project_count") != one.value("project_count") || robots.value(fmt.Sprintf("data.%d.project_count", listed)) != single.value("project_count") {
			t.Errorf("a list and its entry count differently: %s %s %s %s", team.body, one.body, robots.body, single.body)
		}
		return fmt.Sprint(one.value("project_count"), single.value("project_count"),
			roles.value(fmt.Sprintf("data.%d.holders", role)), roles.value(fmt.Sprintf("data.%d.assigned", role)))
	}
	const none = "0 0 map[members:0 service_accounts:0 teams:0] 0"
	const one = "1 1 map[members:1 service_accounts:1 teams:1] 3"
	give(other)
	for name, want := range map[*client]string{owner.client: one, vera: one, rita.client: none, robot: none} {
		if got := counts(name); got != want {
			t.Errorf("%s counts %s with one hidden project, want %s", name.email, got, want)
		}
	}
	give(owner)
	owner.give("member", rita.userID, owner.role("viewer"))
	owner.give("service_account", watcher, owner.role("viewer"))
	for _, name := range []*client{rita.client, robot} {
		if got := counts(name); got != one {
			t.Errorf("%s counts %s with one project of two, want %s", name.email, got, one)
		}
	}
	if got := counts(owner.client); got != "2 2 map[members:1 service_accounts:1 teams:1] 6" {
		t.Errorf("the owner counts %s", got)
	}
}

func TestARoleThatLostItsLastProjectPermission(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	lea, rosa := owner.colleague("lea", "project-member"), owner.newcomer("rosa", authz.MemberRead, authz.RoleManage)
	team, shipper := owner.led("Crew", lea.userID), owner.customRole("Shipper", authz.ProjectRead)
	owner.give("team", team[len(owner.within("/teams/")):], shipper)
	if r := lea.want(200, "GET", team, nil); r.value("project_count") != 1.0 {
		t.Errorf("team = %s", r.body)
	}
	path := owner.within("/roles/" + shipper)
	owner.want(200, "PATCH", path, owner.edit(shipper, object{"permissions": []string{"org:read"}}))
	if r, list := lea.want(200, "GET", team, nil), lea.want(200, "GET", team+"/projects", nil); r.value("project_count") != 0.0 || len(list.items("data", "id")) != 0 {
		t.Errorf("a lead counts %v projects and sees %s", r.value("project_count"), list.body)
	}
	renamed := rosa.want(200, "PATCH", path, owner.edit(shipper, object{"name": "Former"}))
	if renamed.value("assigned") != 0.0 || renamed.value("holders.teams") != 0.0 {
		t.Errorf("role = %s", renamed.body)
	}
	stale := rosa.refused(409, "role_changed", "PATCH", path, object{"name": "Late", "expected_updated_at": "2026-01-01T00:00:00Z"})
	if stale.value("current_role.assigned") != 0.0 {
		t.Errorf("conflict = %s", stale.body)
	}
	rosa.refused(409, "role_in_use", "DELETE", path, nil)
	owner.want(204, "DELETE", team, nil)
	rosa.want(204, "DELETE", path, nil)
}
