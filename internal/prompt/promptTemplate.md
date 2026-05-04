{{ .UserPrompt }}

## Strict Constraints

* Only include articles published within the last 24 hours.
* Retrieve only {{ .TotalItems }} most relevant and significant articles
* Include between 2 and 5 relevant tags per article
* Ensure the date is accurately converted to RFC3339 format
* Exclude those links:
{{- range .Urls }}
  * {{ . }}
{{- end }}

