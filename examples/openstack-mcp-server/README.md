# OpenStack MCP HTTP Server

A standalone HTTP-based Model Context Protocol (MCP) server that exposes OpenStack management tools. This server implements the same functionality as the local tools in the ocstack project but makes them available via HTTP MCP protocol.

## Features

- **HTTP MCP Server**: RESTful API following MCP protocol specifications
- **OpenStack Tools**: All the OpenStack management functions from ocstack
- **Kubernetes Integration**: Uses `oc` commands for OpenStack operator management
- **JSON-RPC 2.0**: Standard MCP protocol over HTTP

## Tools Exposed

| Tool Name | Description | Parameters |
|-----------|-------------|------------|
| `hello` | Simple test function for server connectivity | `name` (optional) - Name to greet |
| `oc` | Execute OpenShift client commands directly | `command` (required) - OpenShift command to execute |
| `get_openstack_control_plane` | Get detailed OpenStack control plane resource information | `namespace` (optional) - Target namespace |
| `check_openstack_svc` | Check status of specific OpenStack services | `service` (required), `namespace` (optional) |
| `get_deployed_version` | Get currently deployed OpenStack version | `namespace` (optional) - Target namespace |
| `get_available_version` | Get available OpenStack version for updates | `namespace` (optional) - Target namespace |
| `needs_minor_update` | Compare versions and check if minor update is available | `namespace` (optional) - Target namespace |
| `get_oscp` | Get OpenStack control plane names in namespace | `namespace` (optional) - Target namespace |
| `trigger_minor_update` | Trigger OpenStack control plane minor update via JSON patch | `namespace` (required), `targetVersion` (required), `openstackVersion` (required), `controlPlaneName` (optional - auto-discovered) |

### Tool Details

#### Core OpenStack Operations
- **`get_deployed_version`**: Returns the currently deployed OpenStack version from the `openstackversion` custom resource
- **`get_available_version`**: Returns the available OpenStack version for updates from the `openstackversion` custom resource  
- **`needs_minor_update`**: Compares deployed vs available versions and determines if a minor update is possible
- **`trigger_minor_update`**: Patches the `openstackversions` resource to trigger a minor update to the specified target version

#### Resource Discovery
- **`get_oscp`**: Lists OpenStack control plane names using `oc get oscp`, useful for identifying resources before operations
- **`get_openstack_control_plane`**: Provides detailed information about control plane resources, trying multiple resource types

#### Service Management  
- **`check_openstack_svc`**: Checks the status of specific OpenStack services within the control plane
- **`oc`**: Direct access to OpenShift client for custom operations not covered by other tools

#### Testing
- **`hello`**: Simple connectivity test to verify MCP server communication

## Installation

```bash
# Create virtual environment
python3 -m venv venv
source venv/bin/activate

# Install dependencies
pip install -r requirements.txt

# Run the server
python server.py
```

## Usage

The server runs on `http://localhost:8080/mcp` by default.

### Connect from ocstack client:

```bash
# In your ocstack project
go run .

# Connect to the HTTP MCP server
Q :> /mcp connect http http://localhost:8080/mcp

# List available tools
Q :> /mcp tools

# Use the tools
Q :> What is the current OpenStack control plane status?
```

## Configuration

Set the following environment variables:

- `KUBECONFIG`: Path to your OpenShift/Kubernetes config
- `MCP_HOST`: Server host (default: localhost)
- `MCP_PORT`: Server port (default: 8080)
- `DEFAULT_NAMESPACE`: Default OpenStack namespace (default: openstack)

## API Endpoints

- `POST /mcp` - Main MCP protocol endpoint
- `GET /health` - Health check
- `GET /tools` - List available tools (for debugging)