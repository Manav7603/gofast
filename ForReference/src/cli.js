const path = require('path');
const chalk = require('chalk');
const prompts = require('./prompts');
const generator = require('./generator');

async function run() {
  console.log(chalk.blue.bold('\n🚀 Welcome to create-boiler-plate\n'));

  try {
    // Get user selections
    const answers = await prompts.askQuestions();
    
    // Validate selections
    validateSelections(answers);
    
    // Generate project
    const targetDir = path.join(process.cwd(), answers.projectName);
    await generator.generate(answers, targetDir);
    
    console.log(chalk.green.bold('\n✅ Project created successfully!\n'));
    console.log(chalk.cyan('Next steps:'));
    console.log(chalk.white(`  cd ${answers.projectName}`));
    console.log(chalk.white('  Read the README.md for setup instructions\n'));
  } catch (error) {
    throw error;
  }
}

function validateSelections(answers) {
  // Auth requires backend
  if (answers.includeAuth && !answers.includeBackend) {
    throw new Error('Authentication requires backend to be enabled');
  }
  
  // Database requires backend
  if (answers.includeDatabase && !answers.includeBackend) {
    throw new Error('Database requires backend to be enabled');
  }
}

module.exports = { run };



