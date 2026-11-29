# Synthetic case: review invalidation on rework (same block)

Sequence (temp repo, bootstrap tool):
1. claim AXI-001 --owner dev
2. submit AXI-001 (evidence PASS for AC01/AC02)
3. claim AXI-002 --owner dev  (provisional, same block M0-AUDIT)
4. submit AXI-002
5. review AXI-002 --reviewer rev --result APPROVED --summary ok
6. review AXI-001 --reviewer rev --result CHANGES_REQUESTED --summary no
   -> output reports re-review needed for AXI-002; invalidate_dependents clears o["review"] for same-block dependents (scripts/tasks.py L360-374)
7. assert: brief AXI-002 shows review=null; done AXI-002 fails with "mandatory review pending or not approved"

Note: invalidate_dependents clears the review but leaves status REVIEW and evidence intact (R10). validate still passes because evidence covers criteria; only done refuses.
