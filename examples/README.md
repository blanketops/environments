# Examples

Ready-to-apply manifests for BlanketOps Environments. Replace every `your-org`, `your-app` and `example.com` value with your own.

| Folder | What it is | Needs real credentials? |
|--------|-----------|-------------------------|
| [`quickstart/`](quickstart/) | Environment + one workload from a public image, on a local kind cluster | No |
| [`secretstores/`](secretstores/) | `ClusterSecretStore` for AWS Secrets Manager, Vault, or a dummy fake store | AWS/Vault: yes |
| [`builds/`](builds/) | The same Build using Kaniko, Buildah, or Buildpacks | Yes (git + registry) |
| [`git-to-deploy/`](git-to-deploy/) | Full flow: GitHub push, build, deploy, state snapshot | Yes |

## Try it (no credentials)

```bash
bops install
kubectl apply -k examples/quickstart/
kubectl get environments -w
```

The Environment stays **Pending** until every child it declares exists, then becomes **Ready**. If required secrets are missing, its status says so.

## Git to deploy

1. Create the secrets your store must hold (see the keys in `secretstores/fake.yaml`: git SSH key and known hosts, registry config, GitHub token, webhook secret).
2. Apply one store: `kubectl apply -f examples/secretstores/vault.yaml`
3. Set `secretStore` in `git-to-deploy/environment.yaml` to match it.
4. Apply: `kubectl apply -k examples/git-to-deploy/`

> `GitRepository` manages a real GitHub repository through Crossplane. Deleting the resource deletes the repository. Try it against a throwaway repo first.

## Security

Never commit real keys, tokens, or registry auth. The fake store contains dummy values only and is for local testing.
