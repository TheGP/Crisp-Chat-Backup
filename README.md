# Crisp Chat Backup

A Go application that backs up chat conversations from Crisp websites to local JSON files.

## Features

- **Automatic Website Discovery**: Connects to your Crisp account and backs up all connected websites
- **Incremental Backups**: Only updates conversations that have changed since the last backup
- **Structured Storage**: Organizes backups by website domain in separate directories
- **JSONL Format**: Stores conversation metadata and messages in JSON Lines format for easy processing

## Prerequisites

- Go 1.25.0 or higher
- Crisp account with API access
- Plugin-level API credentials

## Installation

1. Clone the repository:
```bash
git clone https://github.com/TheGP/Crisp-Chat-Backup.git
cd Crisp-Chat-Backup
```

2. Install dependencies:
```bash
go mod download
```

## Configuration

Create a `.env` file in the project root with your Crisp API credentials:

```env
CRISP_IDENTIFIER=your_plugin_identifier
CRISP_KEY=your_plugin_key
```

### Getting API Credentials

1. Log in to your Crisp dashboard
2. Go to Settings → Integrations → API
3. Create a new plugin-level integration
4. Copy the identifier and key to your `.env` file

For detailed instructions on creating API credentials and plugin authentication, see the [official Crisp API documentation](https://docs.crisp.chat/guides/rest-api/authentication/).

## Usage

Run the backup tool:

```bash
go run .
```

The application will:
1. Connect to the Crisp API using your credentials
2. Discover all websites connected to your account
3. Create a `backups/` directory structure
4. Download conversations for each website
5. Store them in `backups/{domain}/{session_id}.jsonl` format

## Output Structure

```
backups/
├── example.com/
│   ├── session_123.jsonl
│   ├── session_456.jsonl
│   └── ...
└── another-site.com/
    ├── session_789.jsonl
    └── ...
```

Each `.jsonl` file contains:
- **Line 1**: Conversation metadata (JSON)
- **Line 2**: All messages in the conversation (JSON array)

## Building

To build a standalone executable:

```bash
go build -o crisp-backup
./crisp-backup
```

## License

This project is open source. Please check the license file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.