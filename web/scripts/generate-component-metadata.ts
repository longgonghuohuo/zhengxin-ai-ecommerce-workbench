import path from "node:path";
import { fileURLToPath } from "node:url";

import { generateComponentMetadata } from "../vite-plugins/component-scanner.ts";

const scriptDirectory = path.dirname(fileURLToPath(import.meta.url));
const webRoot = path.resolve(scriptDirectory, "..");

generateComponentMetadata(webRoot);
