{{- define "carabiner.account" -}}
{{- if .Values.flint.enabled -}}
{{- .Values.flint.serviceAccountName -}}
{{- else -}}
{{- printf "%s-api" .Release.Name -}}
{{- end -}}
{{- end }}

{{- define "carabiner.bootstrapVolume" -}}
- name: bootstrap-api
  projected:
    defaultMode: 0440
    sources:
      - serviceAccountToken:
          path: token
          expirationSeconds: 600
      - configMap:
          name: kube-root-ca.crt
          items:
            - {key: ca.crt, path: ca.crt}
{{- end }}

{{- define "carabiner.bootstrapSpec" -}}
initContainers:
  - name: wait-for-initialization
    image: {{ .Values.bootstrap.image | quote }}
    {{- include "carabiner.containerSecurity" . | nindent 4 }}
    resources:
      requests: {cpu: 50m, memory: 64Mi}
    volumeMounts:
      - {name: bootstrap-api, mountPath: /var/run/bootstrap, readOnly: true}
    command: ["/bin/sh", "-ec"]
    args:
      - |
        api="https://kubernetes.default.svc/apis/batch/v1/namespaces/$1/jobs"
        shift
        for job in "$@"; do
          echo "Waiting for $job"
          while :; do
            # Reread the projected token on every GET. Keep it out of argv.
            if body=$(curl -qfsS --noproxy '*' --max-time 10 \
                --cacert /var/run/bootstrap/ca.crt \
                --variable token@/var/run/bootstrap/token \
                --expand-header 'Authorization: Bearer {{ "{{token:trim}}" }}' \
                -w '%{http_code}' "$api/$job?pretty=false"); then
              # Kubernetes only sets status.completionTime on successful Jobs.
              case "$body" in
                *'"status":{'*'"completionTime":"'*'"'*200) break ;;
                *'"status":{'*'"type":"Failed","status":"True"'*200)
                  echo "Initialization failed for $job" >&2
                  exit 1 ;;
              esac
            fi
            sleep 3
          done
        done
      - wait-for-initialization
      - {{ .Release.Namespace | quote }}
      {{- range $product := splitList "," (include "carabiner.initializers" .) }}
      - {{ $.Release.Name }}-init-{{ $product }}
      {{- end }}
{{- end }}
