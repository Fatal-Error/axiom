# Proposal: verified identity of who decides

Status: proposed to the owner, not started. Outside M7 (D019).

**What M7 does.** The owner lists who decides (`authorized_people`); one check refuses every other name and who works on the project. The identity is declared: Axiom runs with the permissions of whoever starts it, so an agent on the same account can type a listed name, or edit `tasks.json`. It breaks the protocol and shows only in Git.

**What a verification needs.** Something that the person has and the agent has not, on the same machine and account. A name, a file, an environment variable, a question on the terminal (an agent can drive a terminal) or a key already unlocked for the session do not qualify.

| Option | How | For | Against |
|---|---|---|---|
| A. Signature (recommended) | The person signs the fingerprint of the decision with an SSH key that asks for a touch or a passphrase at each use; Axiom verifies it offline against the public key listed beside the name and records `identity: "verified"` with the signature | Offline, works with any agent, checkable later by anybody with a clone | Key to create and enroll; without a hardware key it is only as strong as the passphrase; one more step for each decision |
| B. Approval on the Git host | A decision counts when it is in a commit approved by the person on a protected branch | Nothing to install, uses accounts that exist | Needs network and a host; not for local work or Micro |
| C. Separate account | Decisions are written by an operating system user that the agent cannot use | Strong on one machine | Administration on three systems; not checkable from a clone |

**Why it is a change of architecture.** A trust root that an agent cannot replace (who may change the listed keys), a signed form for all seven kinds of decision, verification of old records, lost and revoked keys, three operating systems. `axiom verify --approve`, which takes no name today, belongs to the same work.

**Suggested path.** A milestone of its own after the retrospective of M7: threat model and trust root first, then option A, optional for each project (`declared` stays the default, and a project may demand `verified`).
