{{/* Resource name. Defaults to "ekartoteka" so existing resource names stay stable. */}}
{{- define "atu-ekartoteka.fullname" -}}
{{- .Values.fullnameOverride | default "ekartoteka" | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/* Image reference: repository:tag, with an optional @digest pin. */}}
{{- define "atu-ekartoteka.image" -}}
{{- $tag := .Values.image.tag | default .Chart.AppVersion -}}
{{- if .Values.image.digest -}}
{{- printf "%s:%s@%s" .Values.image.repository $tag .Values.image.digest -}}
{{- else -}}
{{- printf "%s:%s" .Values.image.repository $tag -}}
{{- end -}}
{{- end -}}

{{/* Standard labels, added to metadata only. Selectors stay on app=<fullname>. */}}
{{- define "atu-ekartoteka.labels" -}}
app.kubernetes.io/name: {{ include "atu-ekartoteka.fullname" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- end -}}

{{/* Database environment shared by the app and the migrations Job. */}}
{{- define "atu-ekartoteka.databaseEnv" -}}
- name: POSTGRES_USER
  valueFrom:
    secretKeyRef:
      name: {{ .Values.postgres.secretName }}
      key: username
- name: PGPASSWORD
  valueFrom:
    secretKeyRef:
      name: {{ .Values.postgres.secretName }}
      key: password
- name: POSTGRES_DB
  value: {{ .Values.postgres.database | quote }}
- name: DATABASE_URL
  value: {{ printf "postgresql://$(POSTGRES_USER)@%s:%v/$(POSTGRES_DB)" .Values.postgres.writeHost .Values.postgres.port | quote }}
- name: DATABASE_REPLICA_URLS
  value: {{ printf "postgresql://$(POSTGRES_USER)@%s:%v/$(POSTGRES_DB)" .Values.postgres.readHost .Values.postgres.port | quote }}
{{- end -}}
