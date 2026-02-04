// Add to server.js after other middleware
const cookieParser = require('cookie-parser');
const authRoutes = require('./auth');

app.use(cookieParser());
app.use('/auth', authRoutes);



