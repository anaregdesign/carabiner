{{- define "carabiner.labels" -}}
app.kubernetes.io/name: carabiner
app.kubernetes.io/instance: {{ .Release.Name | quote }}
{{- end }}

{{- define "carabiner.storeHost" -}}
{{- printf "%s-store-%d-0.%s-peer.%s.svc.%s" .root.Release.Name .id .root.Release.Name .root.Release.Namespace .root.Values.clusterDomain -}}
{{- end }}

{{- define "carabiner.seeds" -}}
{{- $seeds := list -}}
{{- range $id := list 1 2 3 -}}
{{- $host := include "carabiner.storeHost" (dict "root" $ "id" $id) -}}
{{- $seeds = append $seeds (printf "%d=https://%s:8443" $id $host) -}}
{{- end -}}
{{- join "," $seeds -}}
{{- end }}

{{- define "carabiner.podSecurity" -}}
automountServiceAccountToken: false
securityContext:
  runAsNonRoot: true
  runAsUser: 65532
  runAsGroup: 65532
  fsGroup: 65532
  fsGroupChangePolicy: OnRootMismatch
  seccompProfile:
    type: RuntimeDefault
{{- end }}

{{- define "carabiner.containerSecurity" -}}
securityContext:
  allowPrivilegeEscalation: false
  readOnlyRootFilesystem: true
  capabilities:
    drop: ["ALL"]
{{- end }}

{{- define "carabiner.placement" -}}
affinity:
  podAntiAffinity:
    requiredDuringSchedulingIgnoredDuringExecution:
      - topologyKey: kubernetes.io/hostname
        labelSelector:
          matchLabels:
            {{- include "carabiner.labels" .root | nindent 12 }}
            app.kubernetes.io/component: {{ .component }}
topologySpreadConstraints:
  - topologyKey: topology.kubernetes.io/zone
    maxSkew: 1
    {{- if and (eq .component "store") .root.Values.store.requireThreeZones }}
    minDomains: 3
    whenUnsatisfiable: DoNotSchedule
    {{- else }}
    whenUnsatisfiable: ScheduleAnyway
    {{- end }}
    labelSelector:
      matchLabels:
        {{- include "carabiner.labels" .root | nindent 8 }}
        app.kubernetes.io/component: {{ .component }}
{{- end }}

{{- define "carabiner.waitCatalog" -}}
- name: wait-for-stores
  image: {{ .root.Values.bootstrap.image | quote }}
  {{- include "carabiner.containerSecurity" .root | nindent 2 }}
  resources:
    requests: {cpu: 50m, memory: 64Mi}
  command: ["/bin/sh", "-ec"]
  args:
    - |
      # Query the catalog leader with the designated mTLS identity.
      # Retry only this read. An initializer Job also has a deadline.
      while true; do
        for host in "$@"; do
          status=$(curl -qsS --noproxy '*' --max-time 3 --tlsv1.3 \
            --cert /tls/coordinator/cert.pem --key /tls/coordinator/key.pem \
            --cacert /tls/coordinator/ca.pem -H 'Content-Type: application/json' \
            -H 'Connect-Protocol-Version: 1' --data '{"physicalKey":"MAA="}' \
            -o /dev/null -w '%{http_code}' \
            "https://$host:8443/hitch.cluster.v1.PlacementService/LookupShard") || continue
          if [ "$status" = 200 ]; then exit 0; fi
        done
        sleep 2
      done
    - wait-for-stores
    {{- range $id := list 1 2 3 }}
    - {{ include "carabiner.storeHost" (dict "root" $.root "id" $id) | quote }}
    {{- end }}
  volumeMounts:
    - {name: {{ .volume }}, mountPath: /tls/coordinator, readOnly: true}
{{- end }}

{{- define "carabiner.probes" -}}
startupProbe:
  httpGet: {path: /livez, port: health, scheme: HTTP}
  periodSeconds: 5
  timeoutSeconds: 3
  failureThreshold: 120
livenessProbe:
  httpGet: {path: /livez, port: health, scheme: HTTP}
  periodSeconds: 10
  timeoutSeconds: 3
  failureThreshold: 3
readinessProbe:
  httpGet: {path: /readyz, port: health, scheme: HTTP}
  periodSeconds: 5
  timeoutSeconds: 3
  failureThreshold: 1
{{- end }}
