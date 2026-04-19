using Sandbox;
using System.Text.Json;
using System;
using System.Threading.Tasks;

public sealed class OracleBridge : Component
{
    private WebSocket Socket;

    protected override async void OnStart()
    {
        Socket = new WebSocket();
        Socket.OnMessageReceived += HandleGolangIntel;
        Socket.OnDisconnected += HandleDisconnect;
        
        try 
        {
            // Connect the Source 2 engine to your Golang Brain
            await Socket.Connect("ws://127.0.0.1:1337/ws");
            Log.Info("[SMOD SCENE]: Successfully connected to 1337 Smod Accounting Backend.");
            
            // Send cypherpunk handshake
            await Socket.Send("{\"status\": \"cypherpunk_ready\"}");
        }
        catch (Exception ex)
        {
            Log.Error($"[SMOD SCENE]: Failed to connect to Go Backend. Is it running? Error: {ex.Message}");
        }
    }

    private void HandleGolangIntel(string message)
    {
        Log.Info($"[GOLANG ORACLE]: {message}");
        // Parse the JSON representation here
    }

    private void HandleDisconnect(int status, string reason)
    {
        Log.Info($"[SMOD SCENE]: Disconnected from Go Backend. Status: {status}, Reason: {reason}");
    }
}
