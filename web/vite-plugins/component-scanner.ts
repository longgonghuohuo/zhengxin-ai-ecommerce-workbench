import type { Plugin } from "vite";
import fs from "fs";
import path from "path";

interface ComponentInfo {
  path: string;
  name: string;
  category: "features" | "plugin";
  type: "page" | "component";
}

// 递归获取目录下所有的 .tsx 文件
const getAllTsxFiles = (
  dir: string,
  srcRoot: string,
  fileList: ComponentInfo[] = [],
  category: "features" | "plugin" = "features"
): ComponentInfo[] => {
  if (!fs.existsSync(dir)) {
    return fileList;
  }

  if (fs.lstatSync(dir).isSymbolicLink()) {
    return fileList;
  }

  const realSrcRoot = fs.realpathSync(srcRoot);
  const realDir = fs.realpathSync(dir);
  if (
    realDir !== realSrcRoot &&
    !realDir.startsWith(`${realSrcRoot}${path.sep}`)
  ) {
    throw new Error("Component scanner refused to leave the src directory");
  }

  const entries = fs
    .readdirSync(realDir, { withFileTypes: true })
    .sort((left, right) =>
      left.name === right.name ? 0 : left.name < right.name ? -1 : 1
    );

  entries.forEach((entry) => {
    if (entry.isSymbolicLink()) {
      return;
    }

    const filePath = path.join(realDir, entry.name);
    if (entry.isDirectory()) {
      getAllTsxFiles(filePath, realSrcRoot, fileList, category);
    } else if (entry.isFile()) {
      const realFilePath = fs.realpathSync(filePath);
      if (
        realFilePath !== realSrcRoot &&
        !realFilePath.startsWith(`${realSrcRoot}${path.sep}`)
      ) {
        throw new Error("Component scanner refused to leave the src directory");
      }

      const relativePath = path
        .relative(realSrcRoot, realFilePath)
        .replace(/\\/g, "/");

      if (
        !relativePath.endsWith(".tsx") ||
        relativePath.includes(".test.") ||
        relativePath.includes(".stories.") ||
        !relativePath.includes("/pages/") ||
        relativePath.includes("/components/")
      ) {
        return;
      }

      const componentName =
        extractComponentName(realFilePath) ||
        toPascalCase(path.basename(realFilePath, ".tsx"));

      fileList.push({
        path: relativePath,
        name: componentName,
        category,
        type: "page",
      });
    }
  });
  return fileList;
};

// 提取组件名称（从文件内容中）
const extractComponentName = (filePath: string): string | null => {
  const content = fs.readFileSync(filePath, "utf-8");

  const defaultDeclarationMatch = content.match(
    /export\s+default\s+(?:async\s+)?(?:function|class)\s+(\w+)/
  );
  if (defaultDeclarationMatch) {
    return defaultDeclarationMatch[1];
  }

  const defaultIdentifierMatch = content.match(
    /export\s+default\s+([A-Za-z_$][\w$]*)\s*;?/
  );
  return defaultIdentifierMatch?.[1] || null;
};

// 转换为 PascalCase
const toPascalCase = (str: string): string => {
  return str
    .replace(/[-_](.)/g, (_, char) => char.toUpperCase())
    .replace(/^(.)/, (char) => char.toUpperCase());
};

// 生成组件路径映射
const generateComponentPathMap = (
  components: ComponentInfo[]
): Record<string, string> => {
  const pathMap: Record<string, string> = {};

  components.forEach((component) => {
    // 使用相对路径作为key，组件名作为value
    pathMap[`/src/${component.path}`] = component.name;
  });

  return pathMap;
};

// 生成分类组件选项
const generateComponentOptions = (components: ComponentInfo[]) => {
  const features: any[] = [];
  const plugins: any[] = [];

  // 按模块分组
  const featuresModuleMap = new Map<string, ComponentInfo[]>();
  const pluginsModuleMap = new Map<string, ComponentInfo[]>();

  components.forEach((component) => {
    // 包含所有组件，不仅仅是页面组件
    const pathParts = component.path.split("/");

    if (
      component.category === "features" &&
      pathParts[0] === "features" &&
      pathParts.length >= 2
    ) {
      // 对于 features/module-name/... 格式，放宽长度要求
      const moduleName = pathParts[1]; // module-name

      if (!featuresModuleMap.has(moduleName)) {
        featuresModuleMap.set(moduleName, []);
      }
      featuresModuleMap.get(moduleName)!.push(component);
    } else if (
      component.category === "plugin" &&
      pathParts[0] === "plugins" &&
      pathParts.length >= 2
    ) {
      // 对于 plugins/plugin-name/... 格式，统一按插件名分组
      const pluginName = pathParts[1]; // plugin-name
      
      if (!pluginsModuleMap.has(pluginName)) {
        pluginsModuleMap.set(pluginName, []);
      }
      pluginsModuleMap.get(pluginName)!.push(component);
    }
  });

  // 转换features为选择器格式
  featuresModuleMap.forEach((moduleComponents, moduleName) => {
    const option = {
      label: moduleName,
      value: `features/${moduleName}`,
      type: "folder",
      category: "features",
      children: moduleComponents.map((component) => ({
        label: path.basename(component.path),
        value: component.path,
        type: "file",
        category: component.category,
        name: component.name,
        componentType: component.type, // 添加组件类型信息
      })),
    };
    features.push(option);
  });

  // 转换plugins为选择器格式
  pluginsModuleMap.forEach((pluginComponents, pluginName) => {
    const option = {
      label: `${pluginName} (Plugin)`,
      value: `plugins/${pluginName}`,
      type: "folder",
      category: "plugin",
      children: pluginComponents.map((component) => ({
        label: path.basename(component.path),
        value: `plugin:${component.path}`, // 添加plugin:前缀
        type: "file",
        category: component.category,
        name: component.name,
        componentType: component.type, // 添加组件类型信息
      })),
    };
    plugins.push(option);
  });

  return { features, plugins };
};

export function generateComponentMetadata(
  root: string,
  outputFilePath: string = "src/pathInfo.json"
): void {
  const srcDir = path.join(root, "src");
  const featuresDir = path.join(srcDir, "features");
  const pluginsDir = path.join(srcDir, "plugins");

  const components: ComponentInfo[] = [
    ...getAllTsxFiles(featuresDir, srcDir, [], "features"),
    ...(fs.existsSync(pluginsDir)
      ? getAllTsxFiles(pluginsDir, srcDir, [], "plugin")
      : []),
  ];

  const pathMap = generateComponentPathMap(components);
  const componentOptions = generateComponentOptions(components);

  console.log("📋 Generated options:");
  console.log("  - Features:", componentOptions.features.length);
  console.log("  - Plugins:", componentOptions.plugins.length);

  fs.writeFileSync(
    path.join(root, outputFilePath),
    JSON.stringify(pathMap, null, 2)
  );
  fs.writeFileSync(
    path.join(root, "src/componentOptions.json"),
    JSON.stringify(componentOptions, null, 2)
  );

  console.log("✅ Files generated successfully!");
}

export function componentScannerPlugin(
  outputFilePath: string = "src/pathInfo.json"
): Plugin {
  let root: string;

  // 简化版本：只在构建时扫描，不监听文件变化
  // 如果需要监听，可以在开发时手动重新构建

  return {
    name: "component-scanner",
    configResolved(resolvedConfig) {
      root = resolvedConfig.root;
    },
    buildStart() {
      generateComponentMetadata(root, outputFilePath);
    },
  };
}
