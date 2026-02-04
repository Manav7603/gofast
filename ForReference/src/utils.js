/**
 * Utility functions
 */

function sanitizeProjectName(name) {
  return name.toLowerCase().replace(/[^a-z0-9-_]/g, '-');
}

module.exports = {
  sanitizeProjectName
};



