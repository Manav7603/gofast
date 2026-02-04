const fs = require('fs-extra');
const path = require('path');

/**
 * Recursively replace placeholders in all files
 * Processes text files only, skips binary files
 */
async function replacePlaceholders(dirPath, context) {
  const items = await fs.readdir(dirPath);
  
  for (const item of items) {
    const fullPath = path.join(dirPath, item);
    const stat = await fs.stat(fullPath);
    
    if (stat.isDirectory()) {
      // Skip node_modules and other common directories
      if (item === 'node_modules' || item === '.git') {
        continue;
      }
      
      await replacePlaceholders(fullPath, context);
    } else if (stat.isFile()) {
      await replaceInFile(fullPath, context);
    }
  }
}

/**
 * Replace placeholders in a single file
 * Skips binary files
 */
async function replaceInFile(filePath, context) {
  // Skip binary files
  if (isBinaryFile(filePath)) {
    return;
  }
  
  try {
    let content = await fs.readFile(filePath, 'utf8');
    let modified = false;
    
    // Replace all placeholders
    for (const [placeholder, value] of Object.entries(context)) {
      if (content.includes(placeholder)) {
        content = content.replace(new RegExp(placeholder, 'g'), value);
        modified = true;
      }
    }
    
    if (modified) {
      await fs.writeFile(filePath, content, 'utf8');
    }
  } catch (error) {
    // If file can't be read as text, skip it
    if (error.code === 'ENOENT') {
      throw error;
    }
  }
}

/**
 * Simple binary file detection based on extension
 */
function isBinaryFile(filePath) {
  const binaryExtensions = [
    '.png', '.jpg', '.jpeg', '.gif', '.ico', '.pdf',
    '.zip', '.tar', '.gz', '.exe', '.dll', '.so',
    '.woff', '.woff2', '.ttf', '.eot', '.otf'
  ];
  
  const ext = path.extname(filePath).toLowerCase();
  return binaryExtensions.includes(ext);
}

module.exports = { replacePlaceholders };



