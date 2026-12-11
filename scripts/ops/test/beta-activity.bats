#!/usr/bin/env bats
# Behavior tests of the weekly beta check. The fixture stands in for `gcloud logging read`; no test talks to Google Cloud.

setup() {
	SCRIPT=$BATS_TEST_DIRNAME/../beta-activity.sh
	FIXTURE=$BATS_TEST_DIRNAME/beta-activity.json
}

@test "each installation gets checks, repos, last day, status counts and top reasons, most checks first" {
	run "$SCRIPT" --input "$FIXTURE" --as-of 2026-12-11
	[ "$status" -eq 0 ]
	[ "${lines[0]}" = "installations with checks: 4" ]
	[ "${lines[1]}" = "installation 11: checks=3 repos=2 last=2026-12-10 status: fail=1 pass=2 reasons: none" ]
	[ "${lines[2]}" = "installation 33: checks=3 repos=1 last=2026-12-10 status: unknown=3 reasons: first_policyx3 workflow_changedx1" ]
	[ "${lines[3]}" = "installation 22: checks=2 repos=1 last=2026-12-02 status: pass=2 reasons: none" ]
}

@test "a refusal shows as its http status, and installation 0 is ignored" {
	run "$SCRIPT" --input "$FIXTURE" --as-of 2026-12-11
	[[ $output == *"installation 44: checks=1 repos=0 last=2026-12-10 status: http_403=1"* ]]
	[[ $output != *"installation 0:"* ]]
}

@test "Needs a message lists the quiet and the stuck installations only" {
	run "$SCRIPT" --input "$FIXTURE" --as-of 2026-12-11
	[[ $output == *$'\nNeeds a message\n'* ]]
	needs=${output#*$'\nNeeds a message\n'}
	[ "$needs" = $'installation 22: quiet, last check 2026-12-02 (9 days ago)\ninstallation 33: stuck, 3 unknown in the window' ]
}

@test "an installation is quiet from the seventh day without a check, not before" {
	run "$SCRIPT" --input "$FIXTURE" --as-of 2026-12-08
	needs=${output#*$'\nNeeds a message\n'}
	[[ $needs != *"installation 22"* ]]
	run "$SCRIPT" --input "$FIXTURE" --as-of 2026-12-09
	needs=${output#*$'\nNeeds a message\n'}
	[[ $needs == *"installation 22: quiet"* ]]
}

@test "two unknown results are not stuck" {
	jq '[.[] | select(.jsonPayload.installation_id == 33)][:2]' "$FIXTURE" >"$BATS_TEST_TMPDIR/two.json"
	run "$SCRIPT" --input "$BATS_TEST_TMPDIR/two.json" --as-of 2026-12-11
	needs=${output#*$'\nNeeds a message\n'}
	[ "$needs" = none ]
}

@test "no log lines print an empty report" {
	run "$SCRIPT" --input - --as-of 2026-12-11 <<<'[]'
	[ "$status" -eq 0 ]
	[ "${lines[0]}" = "installations with checks: 0" ]
	[ "${lines[-1]}" = none ]
}

@test "without --input it reads the logs with gcloud, read-only, for the window and project" {
	mkdir "$BATS_TEST_TMPDIR/bin"
	printf '#!/usr/bin/env bash\nprintf "%%s\\n" "$*" >"%s/args"\ncat "%s"\n' "$BATS_TEST_TMPDIR" "$FIXTURE" >"$BATS_TEST_TMPDIR/bin/gcloud"
	chmod +x "$BATS_TEST_TMPDIR/bin/gcloud"
	PATH=$BATS_TEST_TMPDIR/bin:$PATH run "$SCRIPT" --days 21 --project demo-project --as-of 2026-12-11
	[ "$status" -eq 0 ]
	args=$(<"$BATS_TEST_TMPDIR/args")
	[[ $args == "logging read "*"--freshness=21d"*"--project=demo-project"* ]]
	[[ $args == *"gate upload"* ]]
}

@test "the window is 14 days by default" {
	mkdir "$BATS_TEST_TMPDIR/bin"
	printf '#!/usr/bin/env bash\nprintf "%%s\\n" "$*" >"%s/args"\necho "[]"\n' "$BATS_TEST_TMPDIR" >"$BATS_TEST_TMPDIR/bin/gcloud"
	chmod +x "$BATS_TEST_TMPDIR/bin/gcloud"
	PATH=$BATS_TEST_TMPDIR/bin:$PATH CLOUDSDK_CORE_PROJECT='' GOOGLE_CLOUD_PROJECT='' run "$SCRIPT"
	[ "$status" -eq 0 ]
	[[ $(<"$BATS_TEST_TMPDIR/args") == *"--freshness=14d"* ]]
}

@test "bad options fail with a message" {
	run "$SCRIPT" --days 0
	[ "$status" -eq 1 ]
	[[ $output == "error: --days wants"* ]]
	run "$SCRIPT" --as-of yesterday
	[ "$status" -eq 1 ]
	run "$SCRIPT" --days
	[ "$status" -eq 1 ]
	run "$SCRIPT" --nope
	[ "$status" -eq 1 ]
}
