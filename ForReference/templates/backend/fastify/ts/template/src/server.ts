import fastify, { FastifyInstance } from 'fastify';
import cors from '@fastify/cors';
import dotenv from 'dotenv';

dotenv.config();

const server: FastifyInstance = fastify({ logger: true });

// Register CORS
server.register(cors, {
  origin: process.env.FRONTEND_URL || 'http://localhost:__FRONTEND_PORT__',
  credentials: true
});

// Health check route
server.get('/health', async (request, reply) => {
  return { status: 'ok', timestamp: new Date().toISOString() };
});

// API route
server.get('/api', async (request, reply) => {
  return { message: 'Fastify API is running' };
});

// Start server
const start = async () => {
  try {
    await server.listen({ 
      port: parseInt(process.env.PORT || '__BACKEND_PORT__'), 
      host: '0.0.0.0' 
    });
    console.log(`Server running on port ${process.env.PORT || '__BACKEND_PORT__'}`);
  } catch (err) {
    server.log.error(err);
    process.exit(1);
  }
};

start();
