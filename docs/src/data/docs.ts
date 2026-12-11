// Stream Engine documentation identity.
const identity = {
  "name": "Stream Engine",
  "strapline": "Quality comes first",
  "description": "Open-source deterministic stream ranking for Stremio, with optional TorBox playback. Go CLI and self-hosted JSON API.",
  "repoUrl": "https://github.com/amxv/stream-engine",
  "footerText": "An open-source Go CLI and Stremio addon for authorized media."
} as const;

export const siteConfig = {
  name: identity.name,
  strapline: identity.strapline,
  description: identity.description,
  repoUrl: identity.repoUrl,
  accentColor: "#087e69",
  accentColorDark: "#75e0c0",
  footerSections: [
    {
      title: identity.name,
      text: identity.footerText
    },
    {
      title: "What this site covers",
      text:
        "Ranking, labels, configuration, JSON commands and private Vercel deployment."
    },
    {
      title: "Repository",
      linkPrefix: "Source: ",
      linkHref: identity.repoUrl,
      linkLabel: identity.repoUrl.replace("https://", "")
    }
  ]
} as const;

export const docCategories = [
  "Start",
  "Development",
  "Distribution",
  "Reference"
] as const;

export const primaryNav = [
  { href: "/docs", label: "Docs" },
  { href: siteConfig.repoUrl, label: "GitHub", external: true }
];
