import { NestFactory } from '@nestjs/core';
import { AppModule } from './app.module';

async function bootstrap() {
  const app = await NestFactory.create(AppModule);
  
  // Enable CORS
  app.enableCors({
    origin: process.env.FRONTEND_URL || 'http://localhost:__FRONTEND_PORT__',
    credentials: true
  });
  
  await app.listen(process.env.PORT || __BACKEND_PORT__);
  console.log(`Server running on port ${process.env.PORT || __BACKEND_PORT__}`);
}

bootstrap();

