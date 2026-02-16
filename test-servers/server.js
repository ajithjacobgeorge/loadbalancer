const http = require('http');

const port = process.env.PORT || 8081;
const serverId = process.env.SERVER_ID || `server-${port}`;
const controlPlaneUrl = process.env.CONTROL_PLANE_URL || 'http://localhost:8888';
const instanceHost = process.env.INSTANCE_HOST || 'localhost';

const server = http.createServer((req, res) => {
    console.log(`[${serverId}] Received request: ${req.method} ${req.url}`);

    res.writeHead(200, { 'Content-Type': 'application/json' });
    const response = {
        message: 'Hello from In-House Cloud Instance!',
        serverId: serverId,
        port: port,
        timestamp: new Date().toISOString(),
    };

    res.end(JSON.stringify(response, null, 2));
});

function register() {
    const cpUrl = new URL(controlPlaneUrl);
    const data = JSON.stringify({
        id: serverId,
        url: `http://${instanceHost}:${port}`
    });

    const options = {
        hostname: cpUrl.hostname,
        port: cpUrl.port || 80,
        path: '/register',
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Content-Length': data.length
        }
    };

    const req = http.request(options, (res) => {
        if (res.statusCode === 200) {
            console.log(`[${serverId}] Successfully registered with Control Plane`);
        } else {
            console.error(`[${serverId}] Failed to register: ${res.statusCode}`);
        }
    });

    req.on('error', (error) => {
        console.error(`[${serverId}] Control Plane unreachable: ${error.message}`);
    });

    req.write(data);
    req.end();
}

server.listen(port, () => {
    console.log(`Cloud Instance [${serverId}] running at http://localhost:${port}/`);
    // Register immediately and then every 10s
    register();
    setInterval(register, 10000);
});
