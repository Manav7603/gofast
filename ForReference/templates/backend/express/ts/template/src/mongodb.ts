import { MongoClient, Db } from 'mongodb';

let client: MongoClient | null = null;
let db: Db | null = null;

/**
 * Get MongoDB database connection
 * Only creates connection if MONGODB_URL is configured
 */
export async function getDatabase(): Promise<Db | null> {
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
export async function close(): Promise<void> {
  if (client) {
    await client.close();
    client = null;
    db = null;
    console.log('MongoDB connection closed');
  }
}

