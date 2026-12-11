// Stream Engine documentation identity.
const identity = {
  "name": "stream-engine",
  "strapline": "Deterministic stream ranking and labeling",
  "description": "Deterministic stream ranking and labeling",
  "repoUrl": "https://github.com/amxv/stream-engine",
  "footerText": "Deterministic stream ranking and labeling"
} as const;

export const siteConfig = {
  name: identity.name,
  strapline: identity.strapline,
  description: identity.description,
  repoUrl: identity.repoUrl,
  accentColor: "#0369a1",
  accentColorDark: "#38bdf8",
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
