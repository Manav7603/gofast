import express, { Request, Response, NextFunction, Router } from 'express';
import passport from 'passport';
import jwt from 'jsonwebtoken';
import { Strategy as GitHubStrategy } from 'passport-github2';
import { query } from './db';

const router: Router = express.Router();

interface User {
  id: number;
  email: string;
  name: string;
  github_id?: string;
}

interface AuthRequest extends Request {
  user?: User | jwt.JwtPayload;
}

// Configure passport with GitHub OAuth
passport.use(new GitHubStrategy({
    clientID: process.env.GITHUB_CLIENT_ID as string,
    clientSecret: process.env.GITHUB_CLIENT_SECRET as string,
    callbackURL: '/auth/github/callback'
  },
  async (accessToken: string, refreshToken: string, profile: any, done: (error: any, user?: any) => void) => {
    try {
      // Find or create user in database
      const email = profile.emails?.[0]?.value;
      const name = profile.displayName || profile.username;
      
      if (!email) {
        return done(new Error('No email provided'), undefined);
      }
      
      let result = await query(
        'SELECT * FROM users WHERE email = $1',
        [email]
      );
      
      let user: User;
      if (result.rows.length === 0) {
        // Create new user
        result = await query(
          'INSERT INTO users (email, name, github_id) VALUES ($1, $2, $3) RETURNING *',
          [email, name, profile.id]
        );
        user = result.rows[0];
      } else {
        user = result.rows[0];
      }
      
      return done(null, user);
    } catch (error) {
      return done(error as Error, undefined);
    }
  }
));

// Initiate GitHub OAuth flow
router.get('/github',
  passport.authenticate('github', { 
    scope: ['user:email'],
    session: false 
  })
);

// GitHub OAuth callback
router.get('/github/callback',
  passport.authenticate('github', { session: false, failureRedirect: '/login' }),
  (req: AuthRequest, res: Response) => {
    // Generate JWT token
    const token = jwt.sign(
      { id: (req.user as User).id, email: (req.user as User).email },
      process.env.JWT_SECRET as string,
      { expiresIn: '7d' }
    );
    
    // Set JWT in cookie
    res.cookie('token', token, {
      httpOnly: true,
      secure: process.env.NODE_ENV === 'production',
      maxAge: 7 * 24 * 60 * 60 * 1000 // 7 days
    });
    
    // Redirect to frontend
    res.redirect(process.env.FRONTEND_URL || 'http://localhost:__FRONTEND_PORT__');
  }
);

// Get current user
router.get('/me', authenticateJWT, (req: AuthRequest, res: Response) => {
  res.json({ user: req.user });
});

// Logout
router.post('/logout', (req: Request, res: Response) => {
  res.clearCookie('token');
  res.json({ message: 'Logged out successfully' });
});

// JWT authentication middleware
export function authenticateJWT(req: AuthRequest, res: Response, next: NextFunction) {
  const token = req.cookies.token;
  
  if (!token) {
    return res.status(401).json({ error: 'Authentication required' });
  }
  
  try {
    const decoded = jwt.verify(token, process.env.JWT_SECRET as string);
    req.user = decoded;
    next();
  } catch (error) {
    return res.status(401).json({ error: 'Invalid token' });
  }
}

export default router;
