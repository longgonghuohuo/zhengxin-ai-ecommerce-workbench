import type { Plugin } from 'vite';
import fs from 'fs';
import path from 'path';

interface SvgIconInfo {
  name: string;
  path: string;
  content: string;
  pluginName?: string;
}

/**
 * SVG图标加载器插件
 * 自动扫描系统和插件目录中的SVG图标，生成图标注册文件
 */
export function svgIconLoaderPlugin(): Plugin {
  let root: string;
  
  const scanSvgIcons = (): SvgIconInfo[] => {
    const icons: SvgIconInfo[] = [];
    
    // 扫描系统图标目录
    const systemIconsDir = path.join(root, 'src/assets/icons');
    if (fs.existsSync(systemIconsDir)) {
      const systemIcons = scanDirectory(systemIconsDir, '');
      icons.push(...systemIcons);
    }
    
    // 扫描插件图标目录
    const pluginsDir = path.join(root, 'src/plugins');
    if (fs.existsSync(pluginsDir)) {
      const pluginDirs = fs.readdirSync(pluginsDir, { withFileTypes: true })
        .filter(dirent => dirent.isDirectory())
        .map(dirent => dirent.name);
      
      for (const pluginName of pluginDirs) {
        const pluginIconsDir = path.join(pluginsDir, pluginName, 'assets/icons');
        if (fs.existsSync(pluginIconsDir)) {
          const pluginIcons = scanDirectory(pluginIconsDir, pluginName);
          icons.push(...pluginIcons);
        }
      }
    }
    
    return icons;
  };
  
  const scanDirectory = (dir: string, pluginName: string): SvgIconInfo[] => {
    const icons: SvgIconInfo[] = [];
    
    const scanRecursive = (currentDir: string) => {
      const files = fs.readdirSync(currentDir, { withFileTypes: true });
      
      for (const file of files) {
        const fullPath = path.join(currentDir, file.name);
        
        if (file.isDirectory()) {
          scanRecursive(fullPath);
        } else if (file.isFile() && file.name.endsWith('.svg')) {
          const iconName = file.name.replace(/\.svg$/, '');
          
          // 检查图标名称是否合法（不包含空格）
          if (iconName.includes(' ')) {
            console.warn(`SVG icon "${iconName}.svg" contains whitespace and will be skipped`);
            continue;
          }
          
          const content = fs.readFileSync(fullPath, 'utf-8');
          const finalName = pluginName ? `${pluginName}-${iconName}` : iconName;
          
          icons.push({
            name: finalName,
            path: fullPath,
            content,
            pluginName: pluginName || undefined
          });
        }
      }
    };
    
    scanRecursive(dir);
    return icons;
  };
  
  const generateIconRegistry = (icons: SvgIconInfo[]) => {
    // 生成图标注册文件
    const iconMap = icons.reduce((acc, icon) => {
      acc[icon.name] = {
        content: icon.content,
        pluginName: icon.pluginName
      };
      return acc;
    }, {} as Record<string, { content: string; pluginName?: string }>);
    
    const registryContent = `// 自动生成的图标注册文件
// 请勿手动修改此文件

export interface IconInfo {
  content: string;
  pluginName?: string;
}

export const iconRegistry: Record<string, IconInfo> = ${JSON.stringify(iconMap, null, 2)};

export const iconNames = ${JSON.stringify(icons.map(icon => icon.name), null, 2)};

// 按插件分组的图标
export const iconsByPlugin = {
  "system": ${JSON.stringify(icons.filter(icon => !icon.pluginName).map(icon => icon.name), null, 2)},
  ${Object.entries(
      icons
        .filter(icon => icon.pluginName)
        .reduce((acc, icon) => {
          if (!acc[icon.pluginName!]) {
            acc[icon.pluginName!] = [];
          }
          acc[icon.pluginName!].push(icon.name);
          return acc;
        }, {} as Record<string, string[]>)
    )
    .map(([plugin, names]) => `"${plugin}": ${JSON.stringify(names)}`)
    .join(',\n  ')}
};
`;
    
    const outputPath = path.join(root, 'src/lib/icons/registry.ts');
    const outputDir = path.dirname(outputPath);
    
    // 确保输出目录存在
    if (!fs.existsSync(outputDir)) {
      fs.mkdirSync(outputDir, { recursive: true });
    }
    
    fs.writeFileSync(outputPath, registryContent);
    
    // 生成SVG sprite
    generateSvgSprite(icons);
    
    console.log(`✅ Generated icon registry with ${icons.length} icons`);
    if (process.env.NODE_ENV === 'development') {
      console.log('📋 Available icons:', icons.map(icon => icon.name).join(', '));
    }
  };
  
  const generateSvgSprite = (icons: SvgIconInfo[]) => {
    const symbols = icons.map(icon => {
      // 提取SVG内容，移除外层svg标签，转换为symbol
      const content = icon.content
        .replace(/<svg[^>]*>/, '')
        .replace(/<\/svg>/, '')
        .trim();
      
      return `<symbol id="${icon.name}" viewBox="0 0 1024 1024">${content}</symbol>`;
    }).join('\n  ');
    
    const spriteContent = `<svg xmlns="http://www.w3.org/2000/svg" style="display: none;">
  ${symbols}
</svg>`;
    
    const spritePath = path.join(root, 'public/icons-sprite.svg');
    fs.writeFileSync(spritePath, spriteContent);
  };
  
  return {
    name: 'svg-icon-loader',
    configResolved(resolvedConfig) {
      root = resolvedConfig.root;
    },
    buildStart() {
      const icons = scanSvgIcons();
      generateIconRegistry(icons);
    },
    handleHotUpdate({ file }) {
      // 监听SVG文件变化，重新生成注册文件
      if (file.endsWith('.svg') && (file.includes('/assets/icons/') || file.includes('/plugins/'))) {
        const icons = scanSvgIcons();
        generateIconRegistry(icons);
      }
    }
  };
} 