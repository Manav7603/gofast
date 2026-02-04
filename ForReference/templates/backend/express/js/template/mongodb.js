const { MongoClient } = require('mongodb');

let client = null;
let db = null;

/**
 * Get MongoDB database connection
 * Only creates connection if MONGODB_URL is configured
 */
async function getDatabase() {
  if (!process.env.MONGODB_URL) {
    return null;
  }

  if (!db) {
    try {
      client = new MongoClient(process.env.MONGODB_URL);
      await client.connect();
      db = client.db();
      console.log('Connected to MongoDB');
    } catch (error) {
      console.error('MongoDB connection error:', error);
      throw error;
    }
  }

  return db;
}

/**
 * Close MongoDB connection
 */
async function close() {
  if (client) {
    await client.close();
    client = null;
    db = null;
    console.log('MongoDB connection closed');
  }
}

module.exports = {
  getDatabase,
  close
};

