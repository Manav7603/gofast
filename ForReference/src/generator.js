const path = require('path');
const fs = require('fs-extra');
const chalk = require('chalk');
const copier = require('./copier');
const replacer = require('./replacer');
const utils = require('./utils');

async function generate(answers, targetDir) {
  console.log(chalk.yellow('Generating project...'));
  
  // Validate answers
  validateAnswers(answers);
  
  // Check if directory exists
  if (await fs.pathExists(targetDir)) {
    throw new Error(`Directory ${answers.projectName} already exists`);
  }
  
  // Create target directory
  await fs.ensureDir(targetDir);
  
  const templatesDir = path.join(__dirname, '..', 'templates');
  
  // Determine which templates to copy
  const templatesToCopy = getTemplatesToCopy(answers);
  
  console.log(chalk.gray('Copying templates...'));
  
  // Copy all selected templates
  for (const template of templatesToCopy) {
    const sourcePath = path.join(templatesDir, template.path);
    const destPath = template.dest ? path.join(targetDir, template.dest) : targetDir;
    
    await copier.copyTemplate(sourcePath, destPath);
  }
  
  // Prepare replacement context
  const context = buildContext(answers);
  
  console.log(chalk.gray('Applying configurations...'));
  
  // Replace placeholders
  await replacer.replacePlaceholders(targetDir, context);
  
  // Post-process integrations
  await postProcess(answers, targetDir);
  
  console.log(chalk.gray('Finalizing...'));
}

/**
 * Validate answers for invalid combinations
 */
function validateAnswers(answers) {
  // Angular requires TypeScript
  if (answers.frontend === 'angular' && answers.lang === 'js') {
    throw new Error('Angular requires TypeScript');
  }
  
  // NestJS requires TypeScript
  if (answers.backend === 'nestjs' && answers.lang === 'js') {
    throw new Error('NestJS requires TypeScript');
  }
  
  // Auth requires backend
  if (answers.includeAuth && !answers.includeBackend) {
    throw new Error('Authentication requires backend to be enabled');
  }
  
  // Database requires backend
  if (answers.includeDatabase && !answers.includeBackend) {
    throw new Error('Database requires backend to be enabled');
  }
}

function getTemplatesToCopy(answers) {
  const templates = [];
  const lang = answers.lang || 'js';
  
  // Always include base
  templates.push({
    path: 'base',
    dest: ''
  });
  
  // Frontend - dynamic path resolution based on language
  if (answers.frontend) {
    const frontendPath = `frontend/${answers.frontend}/${lang}/template`;
    templates.push({
      path: frontendPath,
      dest: 'frontend'
    });
  }
  
  // Backend - dynamic path resolution based on language
  if (answers.includeBackend && answers.backend) {
    const backendPath = `backend/${answers.backend}/${lang}/template`;
    templates.push({
      path: backendPath,
      dest: 'backend'
    });
  }
  
  // Auth - dynamic path resolution based on language
  // Note: google-sso is JS-only for now, others support both
  if (answers.includeAuth && answers.authType) {
    let authLang = lang;
    // SSO auth templates are in js folder only
    if (answers.authType === 'google-sso') {
      authLang = 'js';
    }
    const authPath = `auth/${answers.authType}/${authLang}/template`;
    templates.push({
      path: authPath,
      dest: 'backend'
    });
  }
  
  // Database - dynamic path resolution based on language
  if (answers.includeDatabase && answers.database) {
    const dbPath = `db/${answers.database}/${lang}/template`;
    templates.push({
      path: dbPath,
      dest: ''
    });
  }
  
  return templates;
}

function buildContext(answers) {
  return {
    __PROJECT_NAME__: answers.projectName,
    __LANGUAGE__: answers.language || 'JavaScript',
    __FRONTEND__: answers.frontend || 'none',
    __BACKEND__: answers.backend || 'none',
    __AUTH_PROVIDER__: answers.authType || 'none',
    __DB_PROVIDER__: answers.database || 'none',
    __AUTH_TYPE__: answers.authType || 'none',
    __BACKEND_PORT__: '5000',
    __FRONTEND_PORT__: '5173',
    __HAS_AUTH__: answers.includeAuth ? 'true' : 'false',
    __HAS_DATABASE__: answers.includeDatabase ? 'true' : 'false',
    __HAS_BACKEND__: answers.includeBackend ? 'true' : 'false'
  };
}

/**
 * Post-process generated files for integrations
 */
async function postProcess(answers, targetDir) {
  // Integrate auth into backend server.js if auth is enabled
  if (answers.includeAuth && answers.includeBackend) {
    await integrateAuth(answers, targetDir);
    
    // Use MongoDB-specific auth file if MongoDB is selected
    if (answers.authType === 'email-password' && answers.database === 'mongodb') {
      await useMongoDBAuth(targetDir, answers.lang);
    }
    
    // Move SSO migrations to root migrations folder if database is enabled
    if (answers.authType === 'google-sso' && answers.includeDatabase) {
      await moveAuthMigrations(targetDir);
    }
  }
}

/**
 * Use MongoDB-specific auth file for email-password
 */
async function useMongoDBAuth(targetDir, lang) {
  const authFile = lang === 'ts' ? 'auth-mongodb.ts' : 'auth-mongodb.js';
  const targetAuthFile = lang === 'ts' ? 'auth.ts' : 'auth.js';
  
  const mongoAuthPath = path.join(targetDir, 'backend', authFile);
  const authPath = path.join(targetDir, 'backend', targetAuthFile);
  
  if (await fs.pathExists(mongoAuthPath)) {
    // Remove the SQL-based auth file
    if (await fs.pathExists(authPath)) {
      await fs.remove(authPath);
    }
    // Rename MongoDB auth to auth.js/ts
    await fs.rename(mongoAuthPath, authPath);
    
    // Remove SQL migrations as they're not needed for MongoDB
    const migrationsPath = path.join(targetDir, 'backend', 'migrations');
    if (await fs.pathExists(migrationsPath)) {
      await fs.remove(migrationsPath);
    }
  }
}

/**
 * Move auth migrations from backend to root migrations folder
 */
async function moveAuthMigrations(targetDir) {
  const authMigrationsPath = path.join(targetDir, 'backend', 'migrations');
  const rootMigrationsPath = path.join(targetDir, 'migrations');
  
  if (!await fs.pathExists(authMigrationsPath)) {
    return;
  }
  
  // Ensure root migrations directory exists
  await fs.ensureDir(rootMigrationsPath);
  
  // Copy migration files from backend/migrations to root migrations
  const files = await fs.readdir(authMigrationsPath);
  for (const file of files) {
    const sourcePath = path.join(authMigrationsPath, file);
    const destPath = path.join(rootMigrationsPath, file);
    
    if ((await fs.stat(sourcePath)).isFile()) {
      await fs.copy(sourcePath, destPath);
    }
  }
  
  // Remove backend/migrations directory
  await fs.remove(authMigrationsPath);
}

/**
 * Integrate authentication into backend server.js or server.ts
 */
async function integrateAuth(answers, targetDir) {
  const lang = answers.lang || 'js';
  const serverFile = lang === 'ts' ? 'src/server.ts' : 'server.js';
  const serverPath = path.join(targetDir, 'backend', serverFile);
  
  if (!await fs.pathExists(serverPath)) {
    return;
  }
  
  let serverContent = await fs.readFile(serverPath, 'utf8');
  
  // Determine integration code based on auth type and language
  let integrationCode = '';
  
  if (lang === 'ts') {
    // TypeScript imports
    if (answers.authType === 'google-jwt' || answers.authType === 'github-oauth' || answers.authType === 'email-password') {
      integrationCode = `
// Authentication middleware
import cookieParser from 'cookie-parser';
import authRoutes from './auth';

app.use(cookieParser());
app.use('/auth', authRoutes);
`;
    } else if (answers.authType === 'google-sso') {
      integrationCode = `
// Authentication middleware
import cookieParser from 'cookie-parser';
import authModule from './auth';

app.use(cookieParser());
app.use(authModule.sessionMiddleware);
app.use(authModule.passport.initialize());
app.use(authModule.passport.session());
app.use('/auth', authModule);
`;
    }
  } else {
    // JavaScript requires
    if (answers.authType === 'google-jwt' || answers.authType === 'github-oauth' || answers.authType === 'email-password') {
      integrationCode = `
// Authentication middleware
const cookieParser = require('cookie-parser');
const authRoutes = require('./auth');

app.use(cookieParser());
app.use('/auth', authRoutes);
`;
    } else if (answers.authType === 'google-sso') {
      integrationCode = `
// Authentication middleware
const cookieParser = require('cookie-parser');
const authModule = require('./auth');

app.use(cookieParser());
app.use(authModule.sessionMiddleware);
app.use(authModule.passport.initialize());
app.use(authModule.passport.session());
app.use('/auth', authModule);
`;
    }
  }
  
  // Insert after the existing middleware section
  serverContent = serverContent.replace(
    'app.use(express.urlencoded({ extended: true }));',
    `app.use(express.urlencoded({ extended: true }));

${integrationCode}`
  );
  
  // Remove the comment about auth routes
  serverContent = serverContent.replace(
    '// Auth routes will be mounted here by auth templates\n// app.use(\'/auth\', authRoutes);\n',
    ''
  );
  
  await fs.writeFile(serverPath, serverContent);
}

module.exports = { generate };

