#!/usr/bin/env bash
# CAR-HA-03. Never use the caller's Kubernetes context or cloud credentials.
set -euo pipefail
umask 077
cd "$(dirname "$0")/../.."
[[ $(docker context inspect --format '{{.Endpoints.docker.Host}}') == unix://* ]]
[[ -z ${DOCKER_HOST:-} || $DOCKER_HOST == unix://* ]]
# CARABINER_SMOKE_MODE selects searchlight.mode (polling, events or disabled).
# Install, upgrade and reuse all keep the same selection. A release never changes mode.
mode=${CARABINER_SMOKE_MODE:-polling}
case "$mode" in
  polling) selection=(--set searchlight.mode=polling) ;;
  events) selection=(-f deploy/helm/events.yaml) ;;
  disabled) selection=(--set searchlight.mode=disabled) ;;
  *) echo "unknown CARABINER_SMOKE_MODE $mode" >&2; exit 2 ;;
esac
export CARABINER_SMOKE_MODE=$mode
export KIND_EXPERIMENTAL_PROVIDER=docker
unset CA_POOL PRIVATE_DNS HELM_KUBEAPISERVER HELM_KUBECONTEXT HELM_KUBETOKEN
cluster="carabiner-$(openssl rand -hex 8)"
context="kind-$cluster"
ns=chart-test
release=car
existing=$(kind get clusters)
if grep -Fxq "$cluster" <<<"$existing"; then exit 1; fi
work=$(mktemp -d "${TMPDIR:-/tmp}/carabiner-kind.XXXXXXXX")
export KUBECONFIG="$work/kubeconfig"
k=(kubectl --context "$context" --namespace "$ns")
h=(helm --kube-context "$context" --namespace "$ns")
cleanup() {
  local status=$?
  if (( status != 0 )) && [[ -s $KUBECONFIG ]]; then
    "${k[@]}" get pods,pvc,jobs -o wide >&2 || true
    "${k[@]}" get events --sort-by=.lastTimestamp | tail -25 >&2 || true
    "${k[@]}" logs -l app.kubernetes.io/instance="$release" --all-containers --prefix --tail=10 --pod-running-timeout=3s >&2 || true
  fi
  kind delete cluster --name "$cluster" --kubeconfig "$KUBECONFIG" || status=1
  find "$work" -depth -delete || status=1
  exit "$status"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

kind version
helm version --short
helm package deploy/helm/carabiner --destination "$work"
chart=("$work"/carabiner-*.tgz)
GOWORK=off go build -mod=readonly -o "$work/smoke" ./deploy/helm/smoke
kind create cluster --name "$cluster" --kubeconfig "$KUBECONFIG" --wait 4m \
  --image kindest/node:v1.36.4@sha256:099e049362a1526b2db71494e1947aae99bd16290d7c895f2b7ea312e3cbfaed --config=- <<'YAML'
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
  - role: control-plane
  - role: worker
  - role: worker
  - role: worker
YAML
"${k[@]}" create namespace "$ns"
bash deploy/helm/test-pki.sh "$context" "$ns" "$release" "$work/pki"
probe() {
  bash deploy/helm/probe.sh "$context" "$ns" "$release" "$work/pki" "$work/smoke" "$1" "$2" smoke001
}
wait_for_ha() {
  "${k[@]}" rollout status "deployment/$release" --timeout=3m
  "${k[@]}" wait --for=condition=Ready pod -l app.kubernetes.io/component=store --timeout=3m
  local group
  for group in api:2 store:3; do
    "${k[@]}" get pod -l "app.kubernetes.io/component=${group%:*}" -o json |
      jq -e --argjson n "${group#*:}" '
        [.items[] | select(.metadata.deletionTimestamp == null)
          | select(all(.status.containerStatuses[]; .ready)) | .spec.nodeName] |
        length == $n and (unique | length) == $n'
  done
}
claims() {
  "${k[@]}" get pvc -o json | jq -er '
    [.items[] | select(.status.phase=="Bound") | [.metadata.uid, .spec.volumeName]] |
    if length==3 then sort else error("expected three bound PVCs") end'
}
api_pods() {
  pods=()
  while IFS= read -r pod; do pods+=("$pod"); done < <(
    "${k[@]}" get pods -l app.kubernetes.io/component=api -o json |
      jq -r '.items[] | select(.metadata.deletionTimestamp == null) | "pod/" + .metadata.name'
  )
  [[ ${#pods[@]} == 2 ]]
}
account_uid() {
  "${k[@]}" get "serviceaccount/$release-api" -o json | jq -er '
    select(.automountServiceAccountToken == false) | .metadata.uid'
}
assert_initialized() {
  # Removing a bootstrap account can leave a stale serviceAccount alias on
  # the live Deployment. Check both the account and the end of Job access.
  "${k[@]}" get jobs,roles,rolebindings -o json | jq -e '.items == []'
  "${k[@]}" get "deployment/$release" -o json | jq -e --arg sa "$release-api" '
    .spec.template.spec | .serviceAccountName == $sa and
      .automountServiceAccountToken == false and
      all(.volumes[]; .name != "bootstrap-api") and
      all(.initContainers[]?; .name != "wait-for-initialization")'
}
flags=(--wait --wait-for-jobs --timeout 10m "${selection[@]}")
jobs=(job/car-init-flashlight)
if [[ $mode != disabled ]]; then jobs+=(job/car-init-searchlight); fi
"${h[@]}" install "$release" "${chart[0]}" "${flags[@]}" --set initialize=true
"${k[@]}" wait --for=condition=Complete "${jobs[@]}" --timeout=30s
wait_for_ha
volumes=$(claims)
account=$(account_uid)
api_pods
for pod in "${pods[@]}" pod/car-store-{1..3}-0; do
  probe "$pod" health
done
probe "${pods[0]}" write
probe "${pods[1]}" read
probe "service/$release" deny

"${h[@]}" upgrade "$release" "${chart[0]}" "${flags[@]}" --set initialize=false
assert_initialized
[[ $(account_uid) == "$account" ]]
wait_for_ha
api_pods
"${k[@]}" delete "${pods[0]}" --wait=false
probe "${pods[1]}" read
"${k[@]}" wait --for=delete "${pods[0]}" --timeout=2m
wait_for_ha
survivor=${pods[1]}
api_pods
for pod in "${pods[@]}"; do
  if [[ $pod != "$survivor" ]]; then
    probe "$pod" health
    probe "$pod" read
  fi
done

# Keep one voter down throughout the check. Only retry reads during elections.
"${k[@]}" scale statefulset/car-store-1 --replicas=0
"${k[@]}" wait --for=delete pod/car-store-1-0 --timeout=2m
deadline=$((SECONDS + 90))
until probe "service/$release" read; do
  (( SECONDS < deadline )) || exit 1
  sleep 2
done
"${k[@]}" scale statefulset/car-store-1 --replicas=1
"${k[@]}" wait --for=create pod/car-store-1-0 --timeout=2m
wait_for_ha
probe pod/car-store-1-0 health
probe "service/$release" read

"${h[@]}" uninstall "$release" --wait --cascade=foreground --timeout 4m
[[ $(claims) == "$volumes" ]]
"${h[@]}" install "$release" "${chart[0]}" "${flags[@]}" --set initialize=false
assert_initialized
[[ $(claims) == "$volumes" ]]
wait_for_ha
probe "service/$release" read
