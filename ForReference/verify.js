#!/usr/bin/env node

/**
 * COMPREHENSIVE VERIFICATION SUITE
 * Tests all valid and invalid combinations of CLI selections
 */

const path = require('path');
const fs = require('fs-extra');
const generator = require('./src/generator');

// Test results tracking
const results = {
  validTests: [],
  invalidTests: [],
  passed: 0,
  failed: 0,
  startTime: Date.now()
};

// Define all possible selections
const SELECTIONS = {
  languages: ['js', 'ts'],
  frontends: ['react-vite', 'nextjs', 'angular'],
  backends: [null, 'express', 'nestjs', 'fastify'],
  auths: [null, 'google-jwt', 'google-sso', 'github-oauth', 'email-password'],
  databases: [null, 'postgres', 'mysql', 'mongodb']
};

// Validity rules
const CONSTRAINTS = {
  // Angular requires TypeScript
  angularRequiresTS: (lang, frontend) => {
    if (frontend === 'angular' && lang === 'js') {
      return { valid: false, reason: 'Angular requires TypeScript' };
    }
    return { valid: true };
  },
  
  // NestJS requires TypeScript
  nestjsRequiresTS: (lang, backend) => {
    if (backend === 'nestjs' && lang === 'js') {
      return { valid: false, reason: 'NestJS requires TypeScript' };
    }
    return { valid: true };
  },
  
  // Auth requires backend
  authRequiresBackend: (auth, backend) => {
    if (auth && !backend) {
      return { valid: false, reason: 'Authentication requires backend' };
    }
    return { valid: true };
  },
  
  // Database requires backend
  databaseRequiresBackend: (database, backend) => {
    if (database && !backend) {
      return { valid: false, reason: 'Database requires backend' };
    }
    return { valid: true };
  }
};

/**
 * Check if a combination is valid
 */
function isValidCombination(combo) {
  const checks = [
    CONSTRAINTS.angularRequiresTS(combo.lang, combo.frontend),
    CONSTRAINTS.nestjsRequiresTS(combo.lang, combo.backend),
    CONSTRAINTS.authRequiresBackend(combo.auth, combo.backend),
    CONSTRAINTS.databaseRequiresBackend(combo.database, combo.backend)
  ];
  
  for (const check of checks) {
    if (!check.valid) {
      return check;
    }
  }
  
  return { valid: true };
}

/**
 * Generate all possible combinations
 */
function generateCombinations() {
  const combinations = [];
  
  for (const lang of SELECTIONS.languages) {
    for (const frontend of SELECTIONS.frontends) {
      for (const backend of SELECTIONS.backends) {
        for (const auth of SELECTIONS.auths) {
          for (const database of SELECTIONS.databases) {
            combinations.push({
              lang,
              frontend,
              backend,
              auth,
              database
            });
          }
        }
      }
    }
  }
  
  return combinations;
}

/**
 * Convert combo to answers format
 */
function comboToAnswers(combo, projectName) {
  return {
    projectName,
    language: combo.lang === 'ts' ? 'TypeScript' : 'JavaScript',
    lang: combo.lang,
    frontend: combo.frontend,
    includeBackend: !!combo.backend,
    backend: combo.backend,
    includeAuth: !!combo.auth,
    authType: combo.auth,
    includeDatabase: !!combo.database,
    database: combo.database
  };
}

/**
 * Verify generated project structure
 */
async function verifyProject(targetDir, combo) {
  const errors = [];
  
  // 1. Check base files
  if (!await fs.pathExists(path.join(targetDir, 'README.md'))) {
    errors.push('Missing README.md');
  }
  
  // 2. Check frontend
  const frontendDir = path.join(targetDir, 'frontend');
  if (!await fs.pathExists(frontendDir)) {
    errors.push('Missing frontend directory');
  } else {
    // Check language-specific files
    if (combo.lang === 'ts') {
      if (!await fs.pathExists(path.join(frontendDir, 'tsconfig.json'))) {
        errors.push('Missing frontend/tsconfig.json for TypeScript');
      }
      // Check for .tsx files in React/Next.js
      if (combo.frontend === 'react-vite') {
        if (!await fs.pathExists(path.join(frontendDir, 'src/App.tsx'))) {
          errors.push('Missing App.tsx for TypeScript React');
        }
      }
    } else {
      // Check for .jsx files in JavaScript
      if (combo.frontend === 'react-vite') {
        if (!await fs.pathExists(path.join(frontendDir, 'src/App.jsx'))) {
          errors.push('Missing App.jsx for JavaScript React');
        }
      }
    }
  }
  
  // 3. Check backend
  if (combo.backend) {
    const backendDir = path.join(targetDir, 'backend');
    if (!await fs.pathExists(backendDir)) {
      errors.push('Missing backend directory');
    } else {
      // Check server file (NestJS uses main.ts, others use server.ts/server.js)
      if (combo.lang === 'ts') {
        const hasServerTs = await fs.pathExists(path.join(backendDir, 'src/server.ts'));
        const hasMainTs = await fs.pathExists(path.join(backendDir, 'src/main.ts'));
        if (!hasServerTs && !hasMainTs) {
          errors.push('Missing src/server.ts or src/main.ts');
        }
      } else {
        if (!await fs.pathExists(path.join(backendDir, 'server.js'))) {
          errors.push('Missing server.js');
        }
      }
      
      // Check tsconfig for TS
      if (combo.lang === 'ts') {
        if (!await fs.pathExists(path.join(backendDir, 'tsconfig.json'))) {
          errors.push('Missing backend/tsconfig.json');
        }
      }
      
      // Check env.example
      if (!await fs.pathExists(path.join(backendDir, 'env.example'))) {
        errors.push('Missing backend/env.example');
      }
    }
  } else {
    // Backend should not exist
    if (await fs.pathExists(path.join(targetDir, 'backend'))) {
      errors.push('Backend directory exists when it should not');
    }
  }
  
  // 4. Check auth
  if (combo.auth && combo.backend) {
    const authFile = combo.lang === 'ts' ? 'auth.ts' : 'auth.js';
    if (!await fs.pathExists(path.join(targetDir, 'backend', authFile))) {
      errors.push(`Missing backend/${authFile}`);
    }
  }
  
  // 5. Check database
  if (combo.database) {
    if (!await fs.pathExists(path.join(targetDir, 'docker-compose.yml'))) {
      errors.push('Missing docker-compose.yml');
    }
    
    // Check docker-compose content
    const dockerCompose = await fs.readFile(path.join(targetDir, 'docker-compose.yml'), 'utf8');
    if (combo.database === 'mongodb' && !dockerCompose.includes('mongodb')) {
      errors.push('docker-compose.yml does not contain mongodb service');
    }
    if (combo.database === 'postgres' && !dockerCompose.includes('postgres')) {
      errors.push('docker-compose.yml does not contain postgres service');
    }
    if (combo.database === 'mysql' && !dockerCompose.includes('mysql')) {
      errors.push('docker-compose.yml does not contain mysql service');
    }
  } else {
    // docker-compose should not exist
    if (await fs.pathExists(path.join(targetDir, 'docker-compose.yml'))) {
      errors.push('docker-compose.yml exists when it should not');
    }
  }
  
  // 6. Check for placeholder remnants
  const readmeContent = await fs.readFile(path.join(targetDir, 'README.md'), 'utf8');
  if (readmeContent.includes('__PROJECT_NAME__') || 
      readmeContent.includes('__LANGUAGE__') ||
      readmeContent.includes('__FRONTEND__')) {
    errors.push('README.md contains unreplaced placeholders');
  }
  
  return errors;
}

/**
 * Test a valid combination
 */
async function testValidCombination(combo, index, total) {
  const projectName = `test-${combo.lang}-${combo.frontend}-${combo.backend || 'no-backend'}-${combo.auth || 'no-auth'}-${combo.database || 'no-db'}`;
  const targetDir = path.join('/tmp/verify', projectName);
  
  const result = {
    combo,
    projectName,
    passed: false,
    errors: [],
    duration: 0
  };
  
  try {
    const startTime = Date.now();
    
    // Clean up
    await fs.remove(targetDir);
    
    // Generate
    const answers = comboToAnswers(combo, projectName);
    await generator.generate(answers, targetDir);
    
    // Verify
    const errors = await verifyProject(targetDir, combo);
    
    result.duration = Date.now() - startTime;
    result.errors = errors;
    result.passed = errors.length === 0;
    
    // Clean up
    await fs.remove(targetDir);
    
  } catch (error) {
    result.errors.push(`Exception: ${error.message}`);
    result.passed = false;
  }
  
  if (result.passed) {
    results.passed++;
    process.stdout.write('.');
  } else {
    results.failed++;
    process.stdout.write('F');
  }
  
  return result;
}

/**
 * Test an invalid combination (should fail)
 */
async function testInvalidCombination(combo, expectedReason) {
  const projectName = `test-invalid-${Date.now()}`;
  const targetDir = path.join('/tmp/verify', projectName);
  
  const result = {
    combo,
    expectedReason,
    passed: false,
    actualError: null
  };
  
  try {
    await fs.remove(targetDir);
    
    const answers = comboToAnswers(combo, projectName);
    await generator.generate(answers, targetDir);
    
    // If we got here, the invalid combination was not blocked
    result.passed = false;
    result.actualError = 'No error thrown (should have been blocked)';
    
  } catch (error) {
    // Good! It should have failed
    result.actualError = error.message;
    result.passed = error.message.includes(expectedReason.split(' ')[0]);
  }
  
  await fs.remove(targetDir);
  
  if (result.passed) {
    results.passed++;
    process.stdout.write('.');
  } else {
    results.failed++;
    process.stdout.write('F');
  }
  
  return result;
}

/**
 * Main verification runner
 */
async function runVerification() {
  console.log('🔍 COMPREHENSIVE VERIFICATION SUITE\n');
  console.log('Generating combination matrix...');
  
  const allCombinations = generateCombinations();
  const validCombinations = [];
  const invalidCombinations = [];
  
  // Separate valid from invalid
  for (const combo of allCombinations) {
    const validation = isValidCombination(combo);
    if (validation.valid) {
      validCombinations.push(combo);
    } else {
      invalidCombinations.push({ combo, reason: validation.reason });
    }
  }
  
  console.log(`\nTotal combinations: ${allCombinations.length}`);
  console.log(`Valid: ${validCombinations.length}`);
  console.log(`Invalid: ${invalidCombinations.length}\n`);
  
  // Test valid combinations
  console.log(`\n📋 Testing ${validCombinations.length} valid combinations...`);
  console.log('(. = pass, F = fail)\n');
  
  for (let i = 0; i < validCombinations.length; i++) {
    const result = await testValidCombination(validCombinations[i], i + 1, validCombinations.length);
    results.validTests.push(result);
  }
  
  // Test invalid combinations (sampling)
  console.log(`\n\n📋 Testing ${invalidCombinations.length} invalid combinations...`);
  console.log('(. = correctly blocked, F = incorrectly allowed)\n');
  
  for (const invalid of invalidCombinations) {
    const result = await testInvalidCombination(invalid.combo, invalid.reason);
    results.invalidTests.push(result);
  }
  
  // Generate report
  console.log('\n\n' + '='.repeat(80));
  await generateReport();
}

/**
 * Generate verification report
 */
async function generateReport() {
  const duration = Date.now() - results.startTime;
  const total = results.passed + results.failed;
  const passRate = ((results.passed / total) * 100).toFixed(2);
  
  console.log('\n📊 VERIFICATION REPORT\n');
  console.log(`Total Tests: ${total}`);
  console.log(`Passed: ${results.passed} ✅`);
  console.log(`Failed: ${results.failed} ❌`);
  console.log(`Pass Rate: ${passRate}%`);
  console.log(`Duration: ${(duration / 1000).toFixed(2)}s\n`);
  
  // Failed valid combinations
  const failedValid = results.validTests.filter(t => !t.passed);
  if (failedValid.length > 0) {
    console.log('❌ FAILED VALID COMBINATIONS:\n');
    for (const test of failedValid.slice(0, 5)) {
      console.log(`Project: ${test.projectName}`);
      console.log(`Combo: ${JSON.stringify(test.combo, null, 2)}`);
      console.log(`Errors:`);
      test.errors.forEach(err => console.log(`  - ${err}`));
      console.log('');
    }
    if (failedValid.length > 5) {
      console.log(`... and ${failedValid.length - 5} more failures\n`);
    }
  }
  
  // Failed invalid combinations (should have been blocked)
  const failedInvalid = results.invalidTests.filter(t => !t.passed);
  if (failedInvalid.length > 0) {
    console.log('❌ INCORRECTLY ALLOWED INVALID COMBINATIONS:\n');
    for (const test of failedInvalid.slice(0, 5)) {
      console.log(`Combo: ${JSON.stringify(test.combo, null, 2)}`);
      console.log(`Expected: ${test.expectedReason}`);
      console.log(`Actual: ${test.actualError}\n`);
    }
    if (failedInvalid.length > 5) {
      console.log(`... and ${failedInvalid.length - 5} more failures\n`);
    }
  }
  
  // Save detailed report
  const reportPath = path.join(__dirname, 'VERIFICATION_REPORT.md');
  await saveDetailedReport(reportPath);
  console.log(`\n📄 Detailed report saved: ${reportPath}\n`);
  
  // Final verdict
  if (results.failed === 0) {
    console.log('🎉 VERIFICATION PASSED: All combinations work correctly!\n');
    process.exit(0);
  } else {
    console.log('⚠️  VERIFICATION FAILED: Some combinations have issues.\n');
    process.exit(1);
  }
}

/**
 * Save detailed markdown report
 */
async function saveDetailedReport(reportPath) {
  let report = `# Verification Report\n\n`;
  report += `**Date**: ${new Date().toISOString()}\n`;
  report += `**Duration**: ${((Date.now() - results.startTime) / 1000).toFixed(2)}s\n\n`;
  
  const total = results.passed + results.failed;
  const passRate = ((results.passed / total) * 100).toFixed(2);
  
  report += `## Summary\n\n`;
  report += `- **Total Tests**: ${total}\n`;
  report += `- **Passed**: ${results.passed} ✅\n`;
  report += `- **Failed**: ${results.failed} ❌\n`;
  report += `- **Pass Rate**: ${passRate}%\n\n`;
  
  report += `## Test Matrix\n\n`;
  report += `| Language | Frontend | Backend | Auth | Database | Result |\n`;
  report += `|----------|----------|---------|------|----------|--------|\n`;
  
  for (const test of results.validTests) {
    const status = test.passed ? '✅' : '❌';
    report += `| ${test.combo.lang} | ${test.combo.frontend} | ${test.combo.backend || 'none'} | ${test.combo.auth || 'none'} | ${test.combo.database || 'none'} | ${status} |\n`;
  }
  
  if (results.failed > 0) {
    report += `\n## Failed Tests\n\n`;
    
    const failedValid = results.validTests.filter(t => !t.passed);
    for (const test of failedValid) {
      report += `### ${test.projectName}\n\n`;
      report += `**Combination:**\n`;
      report += `\`\`\`json\n${JSON.stringify(test.combo, null, 2)}\n\`\`\`\n\n`;
      report += `**Errors:**\n`;
      test.errors.forEach(err => report += `- ${err}\n`);
      report += `\n`;
    }
  }
  
  await fs.writeFile(reportPath, report);
}

// Run verification
runVerification().catch(error => {
  console.error('Fatal error:', error);
  process.exit(1);
});

