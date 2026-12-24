import { t } from "@/i18n";

import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "QUANTIXA",
  // AGPL-3.0 section 13: users of a modified version must be offered its source.
  sourceUrl: "https://github.com/psudobeast/artex",
  version: packageJson.version,
  copyright: `© ${currentYear}, QUANTIXA. Based on ARTEX (AGPL-3.0).`,
  meta: {
    title: t("QUANTIXA — Autonomous Penetration Testing Console"),
    description: t("Console for the LLM-driven autonomous penetration testing system"),
  },
};
