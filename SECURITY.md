# Security

## Report a problem

Write to the address in the [privacy policy](https://wcaanalysis.xyz/privacy-policy) of the site, with "Security" in the subject. Please do not open a public issue for it. Say what you found, the address or file, and how to repeat it.

Only the version at [wcaanalysis.xyz](https://wcaanalysis.xyz) and the `main` branch are maintained.

## What matters here

The site is read-only and has no accounts. These are worth reporting:

- A way to run code in a visitor's browser, such as a competitor or competition name that is not escaped.
- A request that makes the server slow, crash or read files it should not.
- A way around Cloudflare to the server, or to its deploys.
- A secret, state file or personal data in the repository or its history.

Results, names and WCA IDs are public in the WCA's own export. For a correction or a removal, follow the privacy policy instead.

Please test on [your own computer](AGENTS.md#commands), not with heavy traffic against the public site.
