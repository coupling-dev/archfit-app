#!/usr/bin/env bash
# Weekly beta check: what each installation did lately, from the "gate upload" lines of the public service. Read-only.
# docs/operator-guide.md "Weekly beta check" says how to read the output.
#
# Usage: beta-activity.sh [--days N] [--project ID] [--as-of YYYY-MM-DD] [--input FILE]
#   --days N      window to read, default 14
#   --project ID  Google Cloud project; default CLOUDSDK_CORE_PROJECT, GOOGLE_CLOUD_PROJECT, then the gcloud config
#   --as-of DATE  the day the quiet check counts from, default today (UTC)
#   --input FILE  read `gcloud logging read --format=json` output from FILE ('-' is stdin) instead of calling gcloud
set -euo pipefail

QUIET_DAYS=7 # no check this long, after earlier ones: quiet
STUCK_UNKNOWN=3 # this many unknown results in the window: stuck
LIMIT=5000

die() {
	printf 'error: %s\n' "$*" >&2
	exit 1
}

days=14
project=${CLOUDSDK_CORE_PROJECT:-${GOOGLE_CLOUD_PROJECT:-}}
as_of=$(date -u +%F)
input=
while (($#)); do
	case $1 in
	--days | --project | --as-of | --input)
		(($# >= 2)) || die "$1 needs a value"
		case $1 in
		--days) days=$2 ;;
		--project) project=$2 ;;
		--as-of) as_of=$2 ;;
		--input) input=$2 ;;
		esac
		shift 2
		;;
	-h | --help)
		sed -n '2,9p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
		exit 0
		;;
	*) die "unknown option: $1" ;;
	esac
done
[[ $days =~ ^[1-9][0-9]*$ ]] || die "--days wants a whole number of days, got '$days'"
[[ $as_of =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]] || die "--as-of wants YYYY-MM-DD, got '$as_of'"

read_logs() {
	local args=(logging read
		'resource.type="cloud_run_revision" AND (jsonPayload.message="gate upload" OR jsonPayload.msg="gate upload")'
		--freshness="${days}d" --limit="$LIMIT" --format=json)
	[[ -z $project ]] || args+=(--project="$project")
	gcloud "${args[@]}"
}

if [[ -z $input ]]; then
	logs=$(read_logs)
elif [[ $input == - ]]; then
	logs=$(cat)
else
	logs=$(<"$input")
fi
[[ -n $logs ]] || logs='[]'

# One block per installation, most checks first; then the two lists. A refusal has no status: it counts as http_<code>.
jq -r --arg as_of "$as_of" --argjson quiet_days "$QUIET_DAYS" --argjson stuck "$STUCK_UNKNOWN" --argjson limit "$LIMIT" '
	def day: .[0:10];
	def epoch: (. + "T00:00:00Z") | fromdateiso8601;
	def top($n): group_by(.) | map({k: .[0], n: length}) | sort_by(-.n, .k) | .[:$n] | map("\(.k)x\(.n)") | join(" ");
	def counts: group_by(.) | map("\(.[0])=\(length)") | join(" ");

	(map(select((.jsonPayload.installation_id // 0) != 0))
		| group_by(.jsonPayload.installation_id)
		| map({
			id: .[0].jsonPayload.installation_id,
			checks: length,
			repos: ([.[].jsonPayload.repository_id // 0 | select(. != 0)] | unique | length),
			last: ([.[].timestamp] | max | day),
			statuses: [.[].jsonPayload | if (.status // "") != "" then .status else "http_\(.http_status)" end],
			reasons: [.[].jsonPayload.reasons // [] | .[]]
		})
		| map(. + {unknown: (.statuses | map(select(. == "unknown")) | length),
			idle: ((($as_of | epoch) - (.last | epoch)) / 86400 | floor)})
		| sort_by(-.checks, .id)) as $installs
	| (if length >= $limit then "warning: \(length) lines is the read limit; older ones may be missing" else empty end),
	  "installations with checks: \($installs | length)",
	  ($installs[] | "installation \(.id): checks=\(.checks) repos=\(.repos) last=\(.last) status: \(.statuses | counts) reasons: \(.reasons | if length == 0 then "none" else top(3) end)"),
	  "",
	  "Needs a message",
	  ([$installs[] | select(.idle >= $quiet_days) | "installation \(.id): quiet, last check \(.last) (\(.idle) days ago)"]
	   + [$installs[] | select(.unknown >= $stuck) | "installation \(.id): stuck, \(.unknown) unknown in the window"]
	   | if length == 0 then ["none"] else . end | .[])
' <<<"$logs"
