const fs = require('fs');
const readline = require('readline');

const parser = {
  parse: (filePath) => {
    const data = [];
    const rl = readline.createInterface({
      input: fs.createReadStream(filePath),
      crlfDelay: Infinity
    });

    rl.on('line', (line) => {
      data.push(line);
    });

    return new Promise((resolve, reject) => {
      rl.on('close', () => {
        resolve(data);
      });

      rl.on('error', (err) => {
        reject(err);
      });
    });
  }
};

module.exports = parser;