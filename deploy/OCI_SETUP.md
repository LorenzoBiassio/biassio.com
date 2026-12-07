# OCI DevOps Autodeploy Setup (AMD E2.1.Micro)

This setup builds the SvelteKit frontend and `linux/amd64` Go binary on OCI's managed build runner (`build_spec.yaml`), publishes `biassio-release.tar.gz` to **OCI Artifact Registry**, and deploys it to your **AMD E2.1.Micro** VM via **OCI DevOps Instance Group** (`deploy/deployment_spec.yaml`)—no SSH keys in GitHub and no Docker daemon overhead on the 1 GB VM.

---

## 1. Prepare the Micro VM (One-Time)

1. Provision an **AMD E2.1.Micro** Compute instance (Ubuntu 24.04 or Oracle Linux 9) with a public IP.
2. In **OCI Console → Compute → Instance → Oracle Cloud Agent**, make sure the **Compute Instance Run Command** plugin is **Enabled** and **Running**.
3. In **VCN → Security Lists → Ingress Rules**, allow:
   - `0.0.0.0/0` → TCP `80` (HTTP / Let's Encrypt ACME)
   - `0.0.0.0/0` → TCP `443` (HTTPS)
4. Point your DNS `A` records (`biassio.com` and `www.biassio.com`) to the VM's public IP.
5. SSH into the VM once and run `deploy/bootstrap-vm.sh` as root:
   ```bash
   sudo bash bootstrap-vm.sh
   ```

---

## 2. IAM Dynamic Groups & Policies

Create two Dynamic Groups (replace `<COMPARTMENT_OCID>` with your compartment OCID):

- **`biassio-devops-pipelines`**:
  ```text
  ANY {
    resource.type = 'devopsbuildpipeline',
    resource.type = 'devopsdeploypipeline',
    resource.type = 'devopsrepository',
    resource.type = 'devopsconnection'
  }
  ```
- **`biassio-compute-vm`**:
  ```text
  resource.id = '<YOUR_INSTANCE_OCID>'
  ```

Create an IAM Policy in your compartment:
```text
Allow dynamic-group biassio-devops-pipelines to read secret-family in compartment <COMPARTMENT>
Allow dynamic-group biassio-devops-pipelines to manage generic-artifacts in compartment <COMPARTMENT>
Allow dynamic-group biassio-devops-pipelines to read devops-family in compartment <COMPARTMENT>
Allow dynamic-group biassio-devops-pipelines to use instance-family in compartment <COMPARTMENT>
Allow dynamic-group biassio-devops-pipelines to use ons-topics in compartment <COMPARTMENT>
Allow dynamic-group biassio-compute-vm to read generic-artifacts in compartment <COMPARTMENT>
Allow dynamic-group biassio-compute-vm to read devops-family in compartment <COMPARTMENT>
```

---

## 3. OCI Artifact Registry & Vault

1. **OCI Artifact Registry**: Create a repository named `biassio-releases` (mutable or immutable; use `${OCI_BUILD_RUN_ID}` as version so every deploy is immutable and traceable).
2. **OCI Vault**: Store a fine-grained GitHub PAT (read-only access to your `biassio.com` repo) as a Secret.

---

## 4. OCI DevOps Project Wiring

1. Create an **OCI DevOps Project** (requires an OCI Notifications Topic for logging/events).
2. **External Connection**: Add a **GitHub** connection using your Vault PAT.
3. **Environment**: Create a **Compute Instance Group** environment selecting your Micro VM.
4. **Artifacts**:
   - `biassio_release_artifact` → Type: **Generic Artifact**, Source: `biassio-releases`, Path: `biassio-release.tar.gz`, Version: `${RELEASE_VERSION}` (or `latest`).
   - `biassio_deploy_spec` → Type: **Deployment Configuration**, Source: inline or uploaded from `deploy/deployment_spec.yaml`.
5. **Deployment Pipeline**:
   - Add stage **Deploy to Instance Group** → select your Micro VM environment, attach `biassio_deploy_spec` and `biassio_release_artifact`.
6. **Build Pipeline**:
   - Stage 1 (**Managed Build**): Primary source = your GitHub connection + repo + branch `main`, Build spec path = `build_spec.yaml` (default).
   - Stage 2 (**Deliver Artifacts**): Map build output `biassio_release` → `biassio_release_artifact` (version `${OCI_BUILD_RUN_ID}`).
   - Stage 3 (**Trigger Deployment**): Trigger your Deployment Pipeline passing `RELEASE_VERSION=${OCI_BUILD_RUN_ID}`.
7. **Trigger (Autodeploy on GitHub Push)**:
   - Under **Triggers → Create Trigger**, select **GitHub**, copy the generated OCI webhook URL/secret into your GitHub repo (`Settings → Webhooks`) for `push` events on `main`, and bind it to your Build Pipeline.
   - *(Alternative if you prefer pure polling without a GitHub webhook: mirror the GitHub repo into an OCI DevOps Code Repository with a scheduled sync, and trigger the Build Pipeline on mirror updates.)*

---

## 5. Manual Rollback on the VM (If Ever Needed)

The deploy script automatically rolls back if `/healthz` fails and keeps the last 5 releases under `/opt/biassio/releases/`. To roll back manually:
```bash
ls -lt /opt/biassio/releases
sudo ln -sfn /opt/biassio/releases/<TIMESTAMP> /opt/biassio/current
sudo systemctl restart biassio.service
```
SQLite databases in `/var/lib/biassio/data` are outside `/opt/biassio` and are preserved across all deployments and rollbacks.
