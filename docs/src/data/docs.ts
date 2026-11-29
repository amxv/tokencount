// Bootstrap updates only this identity block. Content pages remain agent-owned.
const generatedIdentity = {
  "name": "tokencount",
  "strapline": "Count input tokens with the model provider API",
  "description": "Count input tokens with the model provider API",
  "repoUrl": "https://github.com/amxv/tokencount",
  "footerText": "Count input tokens with the model provider API"
} as const;

export const siteConfig = {
  name: generatedIdentity.name,
  strapline: generatedIdentity.strapline,
  description: generatedIdentity.description,
  repoUrl: generatedIdentity.repoUrl,
  accentColor: "#0369a1",
  accentColorDark: "#38bdf8",
  footerSections: [
    {
      title: generatedIdentity.name,
      text: generatedIdentity.footerText
    },
    {
      title: "What this site covers",
      text:
        "Installation, supported models, and release notes."
    },
    {
      title: "Repository",
      linkPrefix: "Source: ",
      linkHref: generatedIdentity.repoUrl,
      linkLabel: generatedIdentity.repoUrl.replace("https://", "")
    }
  ]
} as const;

export const docCategories = [
  "Start",
  "Reference"
] as const;

export const primaryNav = [
  { href: "/docs", label: "Docs" },
  { href: siteConfig.repoUrl, label: "GitHub", external: true }
];
