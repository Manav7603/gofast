const fs = require('fs-extra');
const path = require('path');

/**
 * Recursively copy a template directory to destination
 * Ensures no silent overwrites - fails on conflicts
 */
async function copyTemplate(sourcePath, destPath) {
  const exists = await fs.pathExists(sourcePath);
  
  if (!exists) {
    throw new Error(`Template not found: ${sourcePath}`);
  }
  
  const stat = await fs.stat(sourcePath);
  
  if (stat.isDirectory()) {
    await fs.ensureDir(destPath);
    const items = await fs.readdir(sourcePath);
    
    for (const item of items) {
      const sourceItem = path.join(sourcePath, item);
      const destItem = path.join(destPath, item);
      
      await copyTemplate(sourceItem, destItem);
    }
  } else {
    // Check if file already exists
    const destExists = await fs.pathExists(destPath);
    
    if (destExists) {
      const fileName = path.basename(destPath);
      
      // Handle mergeable files
      if (fileName === 'package.json') {
        await mergePackageJson(sourcePath, destPath);
        return;
      }
      
      // Skip server-integration.js files (handled separately)
      if (fileName === 'server-integration.js') {
        return;
      }
      
      // For other conflicts, fail loudly
      throw new Error(`File conflict: ${destPath} already exists`);
    }
    
    await fs.copy(sourcePath, destPath);
  }
}

/**
 * Merge package.json files by combining dependencies
 */
async function mergePackageJson(sourcePath, destPath) {
  const sourceContent = await fs.readFile(sourcePath, 'utf8');
  const destContent = await fs.readFile(destPath, 'utf8');
  
  const sourceJson = JSON.parse(sourceContent);
  const destJson = JSON.parse(destContent);
  
  // Merge dependencies
  if (sourceJson.dependencies) {
    destJson.dependencies = {
      ...destJson.dependencies,
      ...sourceJson.dependencies
    };
  }
  
  // Merge devDependencies
  if (sourceJson.devDependencies) {
    destJson.devDependencies = {
      ...destJson.devDependencies,
      ...sourceJson.devDependencies
    };
  }
  
  await fs.writeFile(destPath, JSON.stringify(destJson, null, 2) + '\n');
}

module.exports = { copyTemplate };

