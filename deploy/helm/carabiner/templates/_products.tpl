{{/* Each source has one group and one private redrive topic. Keep the routes
     and their Store policies together. Flint defaults follow scripts/local-whistle.sh
     at anaregdesign/flint@2eb7d27958add640921eda281d2e6ff7c5e293cf. */}}
{{- define "carabiner.lanes" -}}
{{- if .Values.flint.enabled }}
- {lane: reconcile, partitions: 1, attempts: 5, first: 1s, maximum: 8s}
- {lane: mail.auth, partitions: 4, attempts: 6, first: 1s, maximum: 15s}
- {lane: mail.notification, partitions: 2, attempts: 8, first: 2s, maximum: 60s}
- {lane: events, partitions: 2, attempts: 10, first: 5s, maximum: 5m}
- {lane: purge, partitions: 2, attempts: 12, first: 5s, maximum: 10m}
{{- else }}
- {lane: jobs, partitions: 1}
{{- end }}
{{- end -}}

{{/* Both lists share names, grants and partition counts. */}}
{{- define "carabiner.whistle" -}}
{{- $v := .Values -}}
{{- $f := $v.flint -}}
{{- if and $f.enabled (ne (len (uniq (list $v.clientURI $v.operatorURI $v.probeURI $f.documentURI $f.publisherURI))) 5) -}}
{{- fail "Flint requires distinct Document, publisher, Searchlight, operator and probe URIs" -}}
{{- end -}}
{{- $policy := list -}}
{{- $routes := list -}}
{{- $operator := dict "name" "operator" "client_uri" $v.operatorURI -}}
{{- range $lane := include "carabiner.lanes" . | fromYamlArray -}}
{{- $name := "jobs" -}}
{{- $group := "pull" -}}
{{- $redrive := "retry-pull" -}}
{{- $publisher := $v.clientURI -}}
{{- $sub := dict "operators" (list $operator) -}}
{{- if $f.enabled -}}
  {{- $name = printf "flint.%s" $lane.lane -}}
  {{- $group = printf "%s.worker" $name -}}
  {{- $redrive = printf "%s.redrive" $name -}}
  {{- $publisher = $f.publisherURI -}}
  {{- $_ := set $sub "push" (dict "endpoint" (printf "%s/push/%s" $f.workerOrigin $lane.lane)
      "audience" $f.workerOrigin "timeout" "20s") -}}
  {{- $_ := set $sub "max_in_flight" $lane.partitions -}}
  {{- $_ := set $sub "retry" (dict "max_attempts" $lane.attempts "initial_backoff" $lane.first
      "max_backoff" $lane.maximum "multiplier" 2 "jitter" true) -}}
{{- else -}}
  {{- $_ := set $sub "pull_client_uri" $v.clientURI -}}
{{- end -}}
{{- $_ := set $sub "name" $group -}}
{{- $_ := set $sub "redrive_topic" $redrive -}}
{{- $topic := dict "name" $name "publish_client_uri" $publisher "subscriptions" (list $sub) -}}
{{- if eq $name "flint.reconcile" -}}
  {{- $_ := set $topic "tick_interval" "30s" -}}
  {{- $_ := set $topic "tick_on_assignment" true -}}
{{- end -}}
{{- $routes = append $routes $topic -}}
{{- range $id := list $name $redrive -}}
  {{- $policy = append $policy (dict "keyspace" (printf "whistle.%s" $v.namespace)
      "id" $id "partitions" $lane.partitions
      "publishers" (list "whistle") "groups" (dict $group (list "whistle"))
      "retention_bytes" 67108864 "retain_until_ack" true) -}}
{{- end -}}
{{- end -}}
{{- dict "policy" $policy "routes" $routes | mustToJson -}}
{{- end -}}

{{- define "carabiner.messaging" -}}
{{- (include "carabiner.whistle" . | fromJson).policy | mustToJson -}}
{{- end -}}

{{- define "carabiner.grants" -}}
{{- $grants := list -}}
{{- range $product := list "whistle" "searchlight" "flashlight" -}}
{{- $grants = append $grants (printf "coordinator/%s=%s.%s" $product $product $.Values.namespace) -}}
{{- end -}}
{{- join "," $grants -}}
{{- end -}}

{{- define "carabiner.coordinator" -}}
{{- $prefix := upper .product -}}
- name: {{ $prefix }}_HITCH_MODE
  value: direct
- name: {{ $prefix }}_HITCH_SEEDS
  value: {{ include "carabiner.seeds" .root | quote }}
{{- range $file := list "ca" "cert" "key" }}
- name: {{ $prefix }}_HITCH_{{ upper $file }}_FILE
  value: /tls/{{ $.product }}/{{ $file }}.pem
{{- end }}
{{- end -}}

{{- define "carabiner.indexes" -}}
{{- $articles := dict "namespace" .Values.namespace "name" "articles" "fields" (list "body")
    "partitions" 1 "writers" (list .Values.clientURI) -}}
- name: SEARCHLIGHT_INDEXES
  value: {{ list $articles | mustToJson | replace "$" "$$" | quote }}
{{- end -}}

{{- define "carabiner.products" -}}
{{- $f := .Values.flint -}}
{{- $routes := (include "carabiner.whistle" . | fromJson).routes -}}
{{- $namespace := dict "name" .Values.namespace "topics" $routes -}}
{{- $document := ternary $f.documentURI .Values.clientURI $f.enabled -}}
- name: CARABINER_MODE
  value: all
- name: CARABINER_PRODUCTS
  value: whistle,searchlight,flashlight
- name: CARABINER_WORKERS
  value: whistle,searchlight
{{- range $product := list "whistle" "searchlight" "flashlight" }}
{{ include "carabiner.coordinator" (dict "root" $ "product" $product) }}
- name: {{ upper $product }}_TLS_CLIENT_CA_FILE
  {{- if and $f.enabled (ne $product "searchlight") }}
  value: /tls/server/{{ $product }}-ca.pem
  {{- else }}
  value: /tls/server/client-ca.pem
  {{- end }}
{{- end }}
- name: WHISTLE_HITCH_POLICY_FILE
  value: /etc/whistle/policy.json
- name: WHISTLE_NAMESPACES
  value: {{ list $namespace | mustToJson | replace "$" "$$" | quote }}
- name: WHISTLE_CONSUMER_ID
  valueFrom:
    fieldRef: {fieldPath: metadata.uid}
{{ include "carabiner.indexes" . }}
- name: SEARCHLIGHT_CURSOR_KEY_FILE
  value: /tls/server/cursor
- name: SEARCHLIGHT_MAINTENANCE_CONSUMER
  valueFrom:
    fieldRef: {fieldPath: metadata.uid}
- name: SEARCHLIGHT_WORKING_BYTES
  value: "402653184"
- name: FLASHLIGHT_NAMESPACES
  value: {{ list .Values.namespace | mustToJson | quote }}
- name: FLASHLIGHT_TLS_DOCUMENT_CLIENT_URIS
  value: {{ list $document | mustToJson | replace "$" "$$" | quote }}
{{- end -}}

{{- define "carabiner.productVolumes" -}}
- name: messaging
  configMap:
    name: {{ .Release.Name }}-messaging
{{- range $product := list "whistle" "searchlight" "flashlight" }}
- name: {{ $product }}
  secret:
    secretName: {{ $.Release.Name }}-{{ $product }}-tls
    defaultMode: 0440
{{- end }}
{{- end -}}

{{- define "carabiner.productMounts" -}}
- {name: messaging, mountPath: /etc/whistle, readOnly: true}
{{- range $product := list "whistle" "searchlight" "flashlight" }}
- {name: {{ $product }}, mountPath: /tls/{{ $product }}, readOnly: true}
{{- end }}
{{- end -}}
