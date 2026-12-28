# Feasibility review

**Conclusion.** A native SPK is a credible first target. The [Synology developer guide](https://help.synology.com/developer-guide/) covers DSM 7.2.2. Documentation alone cannot certify DSM 7.2 base builds or a specific NAS.

## DSM integration

| Documented mechanism | Proposed use and required proof |
| --- | --- |
| [Build environment](https://help.synology.com/developer-guide/getting_started/prepare_environment.html) and [first package](https://help.synology.com/developer-guide/getting_started/first_package.html) | Map model to platform family. Use a matching toolkit on a Linux builder. Verify manual install, trust prompts, minimum build, CPU, Git HTTPS helpers, CA roots and LFS. Do not label a binary payload noarch. |
| [Lifecycle scripts](https://help.synology.com/developer-guide/synology_package/scripts.html) | Implement start, stop and status. Check restart via stop/start, Package Center controls, enabled and disabled boot states, interrupted jobs and upgrade with existing settings. Confirm whether a dedicated restart action is exposed. |
| [DSM 7 changes](https://help.synology.com/developer-guide/breaking_changes.html) and [package directories](https://help.synology.com/developer-guide/integrate_dsm/fhs.html) | Declare package identity in conf/privilege. Keep configuration in etc, state in var, secrets in restricted private storage and recoverable data in a separately authorized shared folder. Test ACLs, uninstall, reinstall and missing mounts. |
| [Desktop config](https://help.synology.com/developer-guide/integrate_dsm/config.html) | Set dsmuidir and register an icon and URL. Test the DSM-origin path first. Opening an icon grants no API privileges. |
| [Application authentication](https://help.synology.com/developer-guide/integrate_dsm/web_authentication.html) | A package CGI can invoke authenticate.cgi with DSM request context to obtain a signed-in username. Validate the caller separately against an allowed identity policy. Test logout, expired sessions, forged headers, CSRF and direct endpoint access. A separate DNS origin may lack DSM cookies. |
| [System notifications](https://help.synology.com/developer-guide/resource_acquisition/sysnotify.html) | Register notification strings through the resource worker. Verify synodsmnotify or synonotify delivery as the package user, recipient scope and redaction on the target build. Persist incidents even if notification fails. |

A blocked authentication experiment blocks web exposure. Keep the prototype private until a trusted request path is demonstrated. Never collect DSM passwords as a fallback.

## Reuse assessment

| Upstream | Useful precedent | Proposed boundary |
| --- | --- | --- |
| [Gickup](https://github.com/cooperspencer/gickup) (Apache-2.0) and [local destination](https://gickup.dev/configuration/destination_docu/local/) | Mirror and bare modes, LFS and timestamped copies with count retention | Compare fixture outputs and storage costs. A count limit alone can evict healthy history during repeated attacks. Inspect package APIs and dependencies before importing code. |
| [Gitea](https://docs.gitea.com/usage/repository/repo-mirror/) and [Forgejo](https://forgejo.org/docs/latest/user/repo-mirror/) | Periodic pull mirrors and manual synchronization | Useful migration targets and behavior references. Running a forge adds services and does not establish independent recovery points. |
| [python-github-backup](https://github.com/josegonzalez/python-github-backup) (MIT) | Wiki clones and JSON exports for GitHub records | Compare export completeness on a test account. Avoid introducing a second production runtime for this feature alone. |
| [SynoCommunity spksrc](https://github.com/SynoCommunity/spksrc) | Cross-compilation and native package recipes | Evaluate Git and LFS build recipes against the official toolkit. Check exact versions, licenses, redistribution duties and patches before bundling. |

Prefer standard Git and Git LFS binaries behind an adapter. No upstream source has been imported. Package availability and license compatibility remain open.

## GitHub checks

Start with [repository listing](https://docs.github.com/en/rest/repos/repos#list-repositories-for-the-authenticated-user) and read-only metadata. Request Contents read for private Git access. Check actual clone, LFS and organization approval separately. A fine-grained token is scoped to a resource owner and repository selection. Auto-enrollment can only cover visible repositories. See [token management](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens).

Follow pagination to completion, respect Retry-After and rate reset times, back off with jitter and bound retries per account per [GitHub guidance](https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api). Distinguish permissions from throttling. Request additional read scopes only for enabled exporters. Track user-supplied expiry when the API gives no reliable date. Show unknown explicitly.
