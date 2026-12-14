{{/* Resource name: fullnameOverride, or the release name. */}}
{{- define "atu-ekartoteka.fullname" -}}
{{- .Values.fullnameOverride | default .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/* ConfigMap name: configMap.name, or "<fullname>-config". */}}
{{- define "atu-ekartoteka.configMapName" -}}
{{- .Values.configMap.name | default (printf "%s-config" (include "atu-ekartoteka.fullname" .)) -}}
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

{{/* Standard labels, added to metadata only. Selectors use app=<fullname>. */}}
{{- define "atu-ekartoteka.labels" -}}
app.kubernetes.io/name: {{ include "atu-ekartoteka.fullname" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- with .Values.commonLabels }}
{{- toYaml . | nindent 0 }}
{{- end }}
{{- end -}}

{{/* ServiceAccount name: serviceAccount.name, or the fullname. */}}
{{- define "atu-ekartoteka.serviceAccountName" -}}
{{- if .Values.serviceAccount.create -}}
{{- .Values.serviceAccount.name | default (include "atu-ekartoteka.fullname" .) -}}
{{- else -}}
{{- .Values.serviceAccount.name | default "default" -}}
{{- end -}}
{{- end -}}

{{/* Database environment, rendered when database.writeHost is set. */}}
{{- define "atu-ekartoteka.databaseEnv" -}}
- name: POSTGRES_USER
  valueFrom:
    secretKeyRef:
      name: {{ .Values.database.secretName | required "database.secretName is required when database.writeHost is set" }}
      key: username
- name: PGPASSWORD
  valueFrom:
    secretKeyRef:
      name: {{ .Values.database.secretName }}
      key: password
- name: POSTGRES_DB
  value: {{ .Values.database.name | quote }}
- name: DATABASE_URL
  value: {{ printf "postgresql://$(POSTGRES_USER)@%s:%v/$(POSTGRES_DB)" .Values.database.writeHost .Values.database.port | quote }}
- name: DATABASE_REPLICA_URLS
  value: {{ printf "postgresql://$(POSTGRES_USER)@%s:%v/$(POSTGRES_DB)" (.Values.database.readHost | default .Values.database.writeHost) .Values.database.port | quote }}
{{- end -}}
