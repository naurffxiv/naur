import { images } from "../lib/assets";
import type { FightGuideEntry } from "@/components/Homepage/Widgets/FightGuideComponent";

export const markdownFolders = ["ultimate", "savage", "criterion", "extreme"];

export const reservedSlugs = ["index", "groups", "sidebar", "title", "order"];

export const pages = [
  /* Commented out for now, as these pages are not yet implemented
  {
    "name": "Events",
    "link": "/events",
    "login_required": false,
  },
  {
    "name": "Staff",
    "link": "/staff",
    "login_required": true,
  },
  */
];

export const ultimateList: FightGuideEntry[] = [
  {
    title: "Dancing Mad",
    url: "/ultimate/kefka",
    img: "/images/ultimates/kefka/kefka-banner-cropped.avif",
    alt: "Dancing Mad (Ultimate)",
  },
  {
    title: "Futures Rewritten",
    url: "/ultimate/fru",
    img: images.Pandora,
    alt: "Pandora",
  },
  {
    title: "The Omega Protocol",
    url: "/ultimate/top",
  },
  {
    title: "Dragonsong's Reprise",
    url: "/ultimate/dsr",
  },
  {
    title: "The Epic of Alexander",
    url: "/ultimate/tea",
  },
  {
    title: "The Weapon's Refrain",
    url: "/ultimate/uwu",
  },
  {
    title: "The Unending Coil of Bahamut",
    url: "/ultimate/ucob",
  },
];

export const savageList: FightGuideEntry[] = [
  {
    title: "M9S - Vamp Fatale",
    url: "/savage/m9s",
    img: images.m9s,
    alt: "m9s",
  },
  {
    title: "M10S - Red Hot & Deep Blue",
    url: "/savage/m10s",
    img: images.m10s,
    alt: "m10s",
  },
  {
    title: "M11S - The Tyrant",
    url: "/savage/m11s",
    img: images.m11s,
    alt: "m11s",
  },
  {
    title: "M12S - The Lindwurm",
    url: "/savage/m12s",
    img: images.m12s,
    alt: "m12s",
  },
];

export const criterionList: FightGuideEntry[] = [
  {
    title: "Another Merchant's Tale",
    url: "/criterion/merchants-tale",
    img: "/images/criterion/merchants-tale/banner.avif",
    alt: "Another Merchant's Tale",
  },
];

export const extremeList: FightGuideEntry[] = [
  {
    title: "The Unmaking",
    url: "/extreme/the-unmaking",
    img: "/images/extreme/dawntrail/the-unmaking/banner.avif",
    alt: "The Unmaking",
  },
  {
    title: "Hell on Rails",
    url: "/extreme/hell-on-rails",
    img: "/images/extreme/dawntrail/hell-on-rails/banner.avif",
    alt: "Hell on Rails",
  },
  {
    title: "The Windward Wilds",
    url: "/extreme/the-windward-wilds",
    img: "/images/extreme/dawntrail/the-windward-wilds/banner.avif",
    alt: "The Windward Wilds",
  },
  {
    title: "Ageless Necropolis",
    url: "/extreme/ageless-necropolis",
  },
  {
    title: "Recollection",
    url: "/extreme/recollection",
  },
  {
    title: "Sphene's Burden",
    url: "/extreme/sphenes-burden",
  },
  {
    title: "Everkeep",
    url: "/extreme/everkeep",
  },
  {
    title: "Worqor Lar Dor",
    url: "/extreme/worqor-lar-dor",
  },
];

export const otherList = [
  {
    title: "Join our Discord",
    url: "https://discord.gg/naurffxiv",
  },
  {
    title: "Staff Login",
    url: "/auth/login",
  },
  {
    title: "GitHub Repository",
    url: "https://github.com/naurffxiv/naurffxiv",
  },
  {
    title: "Changelog",
    url: "/changelog",
  },
  {
    title: "Privacy Policy",
    url: "/privacy",
  },
  {
    title: "Terms of Service",
    url: "/terms",
  },
  {
    title: "WTFDIG",
    url: "https://wtfdig.info",
  },
  /* Commented out for now, as these pages are not yet implemented
  {
    title: "Events",
    url: "/"
  },
  {
    title: "Staff",
    url: "/"
  },
  */
];
