require('dotenv').config();
const fastify = require('fastify')({ logger: true });

// Register CORS
fastify.register(require('@fastify/cors'), {
  origin: process.env.FRONTEND_URL || 'http://localhost:__FRONTEND_PORT__',
  credentials: true
});

// Health check route
fastify.get('/health', async (request, reply) => {
  return { status: 'ok', timestamp: new Date().toISOString() };
});

// API route
fastify.get('/api', async (request, reply) => {
  return { message: 'Fastify API is running' };
});

// Start server
const start = async () => {
  try {
    await fastify.listen({ port: process.env.PORT || __BACKEND_PORT__, host: '0.0.0.0' });
    console.log(`Server running on port ${process.env.PORT || __BACKEND_PORT__}`);
  } catch (err) {
    fastify.log.error(err);
    process.exit(1);
  }
};

start();

