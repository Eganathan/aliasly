# Aliasly profile format, version 1

A profile is one YAML file named `<profile>.aliasly.yaml`. In a shared repository the files sit at the root;
every other file is ignored. The profile name uses letters, numbers, `-` and `_`, and cannot be `default`.

```yaml
version: 1
aliases:
  - name: deploy                 # letters, numbers, - _ . :
    command: ./deploy.sh {{env}}
    description: Deploy the app  # optional
    params:                      # optional, filled in order
      - name: env                # letters, numbers, _
        description: Target      # optional
        required: false
        default: staging         # written into the command as shell code
        raw: false               # true: the typed value is shell code too
```

`al sync` rejects the whole update if a file is a symlink, repeats an alias name, has an invalid name or an
empty command, or declares a newer `version`. Other keys, such as `settings`, are ignored.
