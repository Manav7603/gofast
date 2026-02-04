const inquirer = require('inquirer');

async function askQuestions() {
  const answers = {};
  
  // 1. Project name
  const { projectName } = await inquirer.prompt([
    {
      type: 'input',
      name: 'projectName',
      message: 'Project name:',
      default: 'my-app',
      validate: (input) => {
        if (/^[a-z0-9-_]+$/i.test(input)) return true;
        return 'Project name can only contain letters, numbers, dashes, and underscores';
      }
    }
  ]);
  answers.projectName = projectName;
  
  // 2. Language
  const { language } = await inquirer.prompt([
    {
      type: 'list',
      name: 'language',
      message: 'Select language:',
      choices: ['JavaScript', 'TypeScript'],
      default: 'JavaScript'
    }
  ]);
  answers.language = language;
  answers.lang = language === 'TypeScript' ? 'ts' : 'js';
  
  // 3. Frontend framework
  const { frontend } = await inquirer.prompt([
    {
      type: 'list',
      name: 'frontend',
      message: 'Select frontend framework:',
      choices: [
        'React (Vite)',
        'Next.js',
        'Angular'
      ]
    }
  ]);
  
  // Map frontend selection to template path
  if (frontend === 'React (Vite)') {
    answers.frontend = 'react-vite';
  } else if (frontend === 'Next.js') {
    answers.frontend = 'nextjs';
  } else if (frontend === 'Angular') {
    answers.frontend = 'angular';
    // Angular is TS-only
    if (answers.lang === 'js') {
      console.log('\nNote: Angular requires TypeScript. Switching to TypeScript.');
      answers.language = 'TypeScript';
      answers.lang = 'ts';
    }
  }
  
  // 4. Authentication
  const { includeAuth } = await inquirer.prompt([
    {
      type: 'confirm',
      name: 'includeAuth',
      message: 'Do you want authentication?',
      default: false
    }
  ]);
  answers.includeAuth = includeAuth;
  
  if (includeAuth) {
    const { authType } = await inquirer.prompt([
      {
        type: 'list',
        name: 'authType',
        message: 'Select authentication type:',
        choices: [
          'Google OAuth (JWT)',
          'Google OAuth (SSO)',
          'GitHub OAuth',
          'Email + Password'
        ]
      }
    ]);
    
    // Map auth selection to template path
    if (authType === 'Google OAuth (JWT)') {
      answers.authType = 'google-jwt';
    } else if (authType === 'Google OAuth (SSO)') {
      answers.authType = 'google-sso';
    } else if (authType === 'GitHub OAuth') {
      answers.authType = 'github-oauth';
    } else if (authType === 'Email + Password') {
      answers.authType = 'email-password';
    }
  }
  
  // 5. Backend
  const { includeBackend } = await inquirer.prompt([
    {
      type: 'confirm',
      name: 'includeBackend',
      message: 'Do you want a backend?',
      default: includeAuth // Default to true if auth is enabled
    }
  ]);
  answers.includeBackend = includeBackend;
  
  if (includeBackend) {
    const { backend } = await inquirer.prompt([
      {
        type: 'list',
        name: 'backend',
        message: 'Select backend framework:',
        choices: [
          'Node.js (Express)',
          'Node.js (NestJS)',
          'Node.js (Fastify)'
        ]
      }
    ]);
    
    // Map backend selection to template path
    if (backend === 'Node.js (Express)') {
      answers.backend = 'express';
    } else if (backend === 'Node.js (NestJS)') {
      answers.backend = 'nestjs';
      // NestJS is TS-only
      if (answers.lang === 'js') {
        console.log('\nNote: NestJS requires TypeScript. Switching to TypeScript.');
        answers.language = 'TypeScript';
        answers.lang = 'ts';
      }
    } else if (backend === 'Node.js (Fastify)') {
      answers.backend = 'fastify';
    }
  } else {
    answers.includeDatabase = false;
  }
  
  // 6. Database (only if backend is enabled)
  if (includeBackend) {
    const { includeDatabase } = await inquirer.prompt([
      {
        type: 'confirm',
        name: 'includeDatabase',
        message: 'Do you want a database?',
        default: includeAuth // Default to true if auth is enabled
      }
    ]);
    answers.includeDatabase = includeDatabase;
    
    if (includeDatabase) {
      const { database } = await inquirer.prompt([
        {
          type: 'list',
          name: 'database',
          message: 'Select database:',
          choices: [
            'PostgreSQL',
            'MySQL',
            'MongoDB'
          ]
        }
      ]);
      
      // Map database selection to template path
      if (database === 'PostgreSQL') {
        answers.database = 'postgres';
      } else if (database === 'MySQL') {
        answers.database = 'mysql';
      } else if (database === 'MongoDB') {
        answers.database = 'mongodb';
      }
    }
  } else {
    answers.includeDatabase = false;
  }
  
  return answers;
}

module.exports = { askQuestions };
