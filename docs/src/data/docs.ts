// Bootstrap updates only this identity block. Content pages remain agent-owned.
const generatedIdentity = {
  "name": "stream-engine",
  "strapline": "Deterministic stream ranking and labeling",
  "description": "Deterministic stream ranking and labeling",
  "repoUrl": "https://github.com/amxv/stream-engine",
  "footerText": "Deterministic stream ranking and labeling"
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
        "Ranking, labels, configuration, JSON commands and private Vercel deployment."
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
  "Development",
  "Distribution",
  "Reference"
] as const;

export const primaryNav = [
  { href: "/docs", label: "Docs" },
  { href: siteConfig.repoUrl, label: "GitHub", external: true }
];
