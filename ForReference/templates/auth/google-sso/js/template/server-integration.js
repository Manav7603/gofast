// Add to server.js after other middleware
const cookieParser = require('cookie-parser');
const authModule = require('./auth');

app.use(cookieParser());
app.use(authModule.sessionMiddleware);
app.use(authModule.passport.initialize());
app.use(authModule.passport.session());
app.use('/auth', authModule);



