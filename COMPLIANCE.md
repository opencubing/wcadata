# Operating checklist

## Before publishing

- Set `WCADATA_OPERATOR` to the responsible person or organization, `WCADATA_PRIVACY_EMAIL` to a working public mailbox they monitor, and `WCADATA_OPERATOR_COUNTRY` to their country of operation. Set them in the service environment, not in Git. Test delivery before publishing. The privacy page omits the operator details when they are not configured.
- Record where the operator is established, where the site is directed and which laws apply. Public results do not make names, WCA IDs or photos anonymous. Where required, document the lawful basis and, if relying on legitimate interests, the balancing assessment, including minors and the effect of shared-competition profiles. Complete any required notice on legal basis, rights, transfers, retention and complaints.
- Check the actual Cloudflare and AWS settings, including bot cookies, analytics, traffic and security logs, access, retention, and processing locations. Review provider terms and any necessary data processing agreements or transfer safeguards. Set the shortest retention needed and update the notice to match. Check whether the deployed browser storage requires consent in applicable jurisdictions; do not enable nonessential storage until that review is done.
- Smoke-test `/terms-of-use`, `/data-sources`, `/privacy-policy`, a profile and its downloads, and `/healthz` on the public hostname. Confirm `www` still redirects with its path and query intact. Do not deploy from an unreviewed tree.

## Corrections and removal requests

1. Acknowledge the request through the operator mailbox. Record its date and deadline, verify identity only as needed, and retain as little as possible. Do not ask for sensitive documents by ordinary email or put personal requests in public issues.
2. Find affected public pages, downloadable charts, images and cached copies. For an official-record error, direct the requester to the WCA as appropriate, and still assess whether WCA Analysis must restrict or correct its own copy. If the latest export already includes a correction or removal, refresh it and verify the result.
3. If action cannot wait for the next WCA export, isolate the affected content and stop serving it until a verified fix is ready. Check profile variants, shared-competition lists and chart exports that name the person. Purge affected URLs from the CDNs in use, and check that older snapshots or a rollback cannot re-expose the removed data. Escalate if copies held by others are outside the operator's control.
4. Keep a minimal record of the decision and answer, and delete supporting material when no longer needed. Recheck public URLs and cache variants after any correction or removal.

## Release checks

- Use [WCAG 2.2 AA](https://www.w3.org/TR/WCAG22/) as the target. Test keyboard focus and navigation, zoom and mobile reflow, contrast, screen-reader labels, and whether chart summaries and underlying data can be used without relying on color, hover or JavaScript. Automated checks do not certify conformance.
- Check WCA credit and the export date in HTML and SVG. CSV keeps its standard header and data rows; its filename carries the export date, and the download response links to the source and attribution. Include the attribution when publishing a CSV outside this site.
- Keep the site's mark distinct from the WCA logo and make independence clear. Keep third-party license notices with redistributed assets: [Inter](internal/web/static/fonts/inter-LICENSE.txt), [Newsreader](internal/web/static/fonts/newsreader-LICENSE.txt), [Noto Sans](internal/sharecard/fonts/noto-LICENSE.txt) and [flag icons](internal/web/static/icons/flags-LICENSE.txt). WCA avatars are separate from the results export; review their permitted use, especially before any new storage, redistribution or use in advertising.
- Keep SSH ingress restricted and the Cloudflare Tunnel credential out of Git and Terraform. Check temporary access rules, who can deploy, and that rollback restores a known-good release without restoring removed personal data. Use a non-production recovery exercise to verify the documented rollback and data rebuild.

## Before monetizing

No advertising or tracking is enabled by this checklist. Label paid placements clearly, disclose affiliate relationships where readers see the links, and review the rules for the markets involved. Before adding any third-party ad or analytics script, review consent, cookies, data sharing, and children's privacy. Keep those scripts disabled until the necessary controls and notices are in place.
