import React, { useState, useEffect } from 'react';
import './App.css';
import { 
  Login, 
  GetPorts, 
  ConnectPort, 
  DisconnectPort, 
  GetFirmwareVersion, 
  SelectFirmwareFile, 
  UpdateFirmware 
} from "../wailsjs/go/main/App";
import { EventsOn, EventsOff } from "../wailsjs/runtime/runtime";
import logoMain from './assets/images/logo_main.jpeg';
import logoIcon from './assets/images/logo_icon.jpeg';
import {
    Box, Button, Select, MenuItem, FormControl, InputLabel,
    Typography, LinearProgress, Alert, Snackbar
} from '@mui/material';

function App() {
    // Auth States
    const [isLoggedIn, setIsLoggedIn] = useState(false);
    const [username, setUsername] = useState('');
    const [password, setPassword] = useState('');
    const [loginError, setLoginError] = useState('');
    const [isLoggingIn, setIsLoggingIn] = useState(false);

    // Connection States
    const [ports, setPorts] = useState([]);
    const [selectedPort, setSelectedPort] = useState('');
    const [selectedBaud, setSelectedBaud] = useState('115200');
    const [isConnected, setIsConnected] = useState(false);
    const [connectionLoading, setConnectionLoading] = useState(false);

    // Firmware States
    const [firmwareVersion, setFirmwareVersion] = useState('Device not connected');
    const [selectedFilePath, setSelectedFilePath] = useState('');
    const [upgradeProgress, setUpgradeProgress] = useState(0);
    const [upgradeStatus, setUpgradeStatus] = useState('');
    const [isUpgrading, setIsUpgrading] = useState(false);
    const [error, setError] = useState('');

    // General UI States
    const [showHelp, setShowHelp] = useState(false);

    // Fetch ports on login
    useEffect(() => {
        if (isLoggedIn) {
            GetPorts().then(portsList => {
                setPorts(portsList);
                if (portsList && portsList.length > 0) {
                    setSelectedPort(portsList[0]);
                }
            }).catch(err => console.error("Error fetching ports:", err));
        }
    }, [isLoggedIn]);

    // Setup event listeners for firmware update
    useEffect(() => {
        const handleStart = (msg) => {
            setIsUpgrading(true);
            setUpgradeProgress(0);
            setUpgradeStatus(msg || 'Starting firmware update...');
            setError(''); // Clear previous errors
        };

        const handleProgress = (progress) => {
            setUpgradeProgress(progress);
            setUpgradeStatus(`Flashing firmware... ${Math.round(progress)}%`);
        };

        const handleSuccess = (msg) => {
            setIsUpgrading(false);
            setUpgradeProgress(100);
            setUpgradeStatus(msg || 'Upgrade successful!');
            setError('');
            // Update firmware version label after a short delay
            setTimeout(() => {
                setFirmwareVersion('Fetching...');
                GetFirmwareVersion().then(setFirmwareVersion);
            }, 1000);
        };

        const handleStatus = (msg) => {
            setUpgradeStatus(msg);
        };

        const handleError = (errMsg) => {
            setIsUpgrading(false);
            setError(errMsg || 'An unknown error occurred.');
            setUpgradeStatus('Upgrade failed');
        };

        EventsOn("fw_update_start", handleStart);
        EventsOn("fw_update_progress", handleProgress);
        EventsOn("fw_update_status", handleStatus);
        EventsOn("fw_update_success", handleSuccess);
        EventsOn("fw_update_failed", handleError);

        return () => {
            EventsOff("fw_update_start");
            EventsOff("fw_update_progress");
            EventsOff("fw_update_status");
            EventsOff("fw_update_success");
            EventsOff("fw_update_failed");
        };
    }, []);

    const handleLogin = (e) => {
        e.preventDefault();
        if (!username || !password) {
            setLoginError("Please enter both username and password.");
            return;
        }
        setIsLoggingIn(true);
        setLoginError('');
        
        Login(username, password).then((success) => {
            setIsLoggingIn(false);
            if (success) {
                setIsLoggedIn(true);
            } else {
                setLoginError("Invalid username or password.");
            }
        }).catch(() => {
            setIsLoggingIn(false);
            setLoginError("An error occurred during login.");
        });
    };

    const handleConnectionToggle = () => {
        if (isConnected) {
            setConnectionLoading(true);
            DisconnectPort().then((success) => {
                setConnectionLoading(false);
                if (success) {
                    setIsConnected(false);
                    setFirmwareVersion('Device not connected');
                    setSelectedFilePath('');
                    setUpgradeProgress(0);
                    setUpgradeStatus('');
                }
            });
        } else {
            if (!selectedPort) {
                alert("Please select a valid serial port.");
                return;
            }
            setConnectionLoading(true);
            ConnectPort(selectedPort, parseInt(selectedBaud, 10)).then((errMsg) => {
                setConnectionLoading(false);
                if (!errMsg) {
                    setIsConnected(true);
                    GetFirmwareVersion().then(setFirmwareVersion);
                    setError('');
                } else {
                    setError(errMsg);
                }
            });
        }
    };

    const handleFileSelect = () => {
        if (!isConnected) return;
        SelectFirmwareFile().then((path) => {
            if (path) {
                setSelectedFilePath(path);
            }
        });
    };

    const handleFirmwareUpgrade = () => {
        if (!isConnected || !selectedFilePath || isUpgrading) return;
        UpdateFirmware(selectedFilePath);
    };

    const handleCancelUpgrade = () => {
        if (isUpgrading) {
            // Assuming a CancelFirmwareUpdate function exists in Go
            // If not, this needs to be implemented in the backend.
            // For now, it will just update the UI state.
            console.log("Requesting cancellation...");
            // CancelFirmwareUpdate(); // This should be a call to the backend
            setIsUpgrading(false);
            setUpgradeStatus("Upgrade canceled by user.");
        }
    };

    const handleLogout = () => {
        setIsLoggedIn(false);
        setUsername('');
        setPassword('');
        setIsConnected(false);
        setSelectedFilePath('');
        setUpgradeProgress(0);
        setUpgradeStatus('');
        setFirmwareVersion('Device not connected');
        setError('');
    };

    // Refresh ports periodically
    useEffect(() => {
        const interval = setInterval(() => {
            if (isLoggedIn) {
                GetPorts().then(setPorts).catch(err => console.error("Error fetching ports:", err));
            }
        }, 3000);

        return () => clearInterval(interval);
    }, [isLoggedIn]);

    // Handle upload progress and status events
    useEffect(() => {
        const handleUploadProgress = (progress) => {
            setUploadProgress(progress);
        };

        const handleUploadStatus = (status) => {
            setUploading(false);
            setUploadStatus(status);
        };

        const handleUploadError = (errMsg) => {
            setUploading(false);
            setError(errMsg);
            setUploadStatus('Upload failed');
        };

        EventsOn("uploadProgress", handleUploadProgress);
        EventsOn("uploadStatus", handleUploadStatus);
        EventsOn("uploadError", handleUploadError);

        return () => {
            EventsOff("uploadProgress", handleUploadProgress);
            EventsOff("uploadStatus", handleUploadStatus);
            EventsOff("uploadError", handleUploadError);
        };
    }, []);

    const handleFileChange = (event) => {
        if (event.target.files) {
            setSelectedFilePath(event.target.files[0]);
        }
    };

    const handleUpload = async () => {
        if (!selectedPort || !selectedFilePath) {
            setError('Please select a port and a firmware file.');
            return;
        }
        setError('');
        setUploadStatus('');
        setUploading(true);
        setUploadProgress(0);

        try {
            // This is a simplified representation. In a real Wails app,
            // you would use runtime.OpenFileDialog() to get the file path.
            // The `firmwareFile.path` is not standard in browsers but illustrates the intent.
            const path = selectedFilePath.path || "C:\\Users\\VMO\\Desktop\\Pumptronics\\firmware.bin"; // Placeholder
            const result = await UpdateFirmware(selectedPort, selectedBaud, path);
            setUploadStatus(result);
        } catch (err) {
            setError('Upload failed: ' + err);
            setUploading(false);
        }
    };

    const handleCancel = () => {
        // Implement cancel logic if needed
    };

    const handleRetry = () => {
        handleUpload();
    };

    if (!isLoggedIn) {
        return (
            <div id="App">
                <div className="orb orb-1"></div>
                <div className="orb orb-2"></div>
                
                <div className="login-container">
                    <div className="login-card">
                        <div className="login-header">
                            <img src={logoMain} alt="Pumptronics" className="app-logo" />
                            <p className="login-subtitle">Firmware Utility</p>
                        </div>
                        <form className="login-form" onSubmit={handleLogin}>
                            <div className="form-group">
                                <label htmlFor="username">Username</label>
                                <input 
                                    type="text" 
                                    id="username" 
                                    className="input-field"
                                    placeholder="Enter username"
                                    value={username}
                                    onChange={(e) => setUsername(e.target.value)}
                                    autoComplete="username"
                                />
                            </div>
                            <div className="form-group">
                                <label htmlFor="password">Password</label>
                                <input 
                                    type="password" 
                                    id="password" 
                                    className="input-field"
                                    placeholder="Enter password"
                                    value={password}
                                    onChange={(e) => setPassword(e.target.value)}
                                    autoComplete="current-password"
                                />
                            </div>
                            <button type="submit" className="login-button" disabled={isLoggingIn}>
                                {isLoggingIn ? "Logging in..." : "Login"}
                            </button>
                        </form>
                        {loginError && (
                            <div className="login-error">
                                <span>⚠️</span> {loginError}
                            </div>
                        )}
                    </div>
                </div>
            </div>
        );
    }

    return (
        <div id="App">
            <div className="orb orb-1"></div>
            <div className="orb orb-2"></div>

            <div className="dashboard-container">
                {/* Navbar/Header */}
                <header className="dashboard-header">
                    <div className="brand">
                        <img src={logoMain} alt="Pumptronics" className="app-logo-header" />
                        <span className={`status-dot ${isConnected ? 'status-connected' : 'status-disconnected'}`}></span>
                        <span style={{ fontSize: '0.85rem', color: 'var(--text-secondary)', marginLeft: '0.5rem' }}>
                            {isConnected ? 'Connected' : 'Disconnected'}
                        </span>
                    </div>
                    <div className="header-menu">
                        <button className="menu-button" onClick={() => setShowHelp(true)}>
                            <span>❓</span> Help
                        </button>
                        <button className="menu-button logout-btn" onClick={handleLogout}>
                            <span>🚪</span> Logout
                        </button>
                    </div>
                </header>

                {/* Dashboard Core */}
                <main className="dashboard-body">
                    
                    {/* Top Section: Serial Connection */}
                    <section className="section-card">
                        <h3>🔌 Serial Port Connection</h3>
                        <div className="connection-grid">
                            <div className="dropdown-container">
                                <label htmlFor="serial-port">Serial Port</label>
                                <select 
                                    id="serial-port" 
                                    className="select-input"
                                    value={selectedPort}
                                    onChange={(e) => setSelectedPort(e.target.value)}
                                    disabled={isConnected}
                                >
                                    {ports.length === 0 ? (
                                        <option value="">No Ports Detected</option>
                                    ) : (
                                        ports.map((port, idx) => (
                                            <option key={idx} value={port}>{port}</option>
                                        ))
                                    )}
                                </select>
                            </div>
                            <div className="dropdown-container">
                                <label htmlFor="baud-rate">Baud Rate</label>
                                <select 
                                    id="baud-rate" 
                                    className="select-input"
                                    value={selectedBaud}
                                    onChange={(e) => setSelectedBaud(e.target.value)}
                                    disabled={isConnected}
                                >
                                    <option value="9600">9600 bps</option>
                                    <option value="19200">19200 bps</option>
                                    <option value="38400">38400 bps</option>
                                    <option value="57600">57600 bps</option>
                                    <option value="115200">115200 bps</option>
                                </select>
                            </div>
                            <button 
                                className={`connect-button ${isConnected ? 'btn-disconnect' : 'btn-connect'}`}
                                onClick={handleConnectionToggle}
                                disabled={connectionLoading}
                            >
                                {connectionLoading ? 'Processing...' : (isConnected ? 'Disconnect' : 'Connect')}
                            </button>
                        </div>
                    </section>

                    {/* Bottom Section: Firmware Upgrade */}
                    <section className="section-card" style={{ flex: 1, minHeight: '260px', display: 'flex', flexDirection: 'column' }}>
                        <h3>🛠️ Firmware Upgrade</h3>
                        
                        <div className="firmware-upgrade-container" style={{ flex: 1 }}>
                            {/* Left Division: Current Version */}
                            <div className="firmware-left">
                                <div className="firmware-icon">💾</div>
                                <span className="version-label">Current Firmware</span>
                                <div className="version-value">{firmwareVersion}</div>
                                {isConnected && (
                                    <button 
                                        className="refresh-version-btn"
                                        disabled={isUpgrading}
                                        onClick={() => {
                                            setFirmwareVersion('Fetching...');
                                            GetFirmwareVersion().then(setFirmwareVersion);
                                        }}
                                        title="Refresh Version"
                                    >
                                        🔄 Refresh
                                    </button>
                                )}
                            </div>

                            {/* Right Division: File Selector and Action */}
                            <div className="firmware-right">
                                <div className="file-selector-wrapper">
                                    <div 
                                        className={`file-label ${!isConnected ? 'disabled' : ''}`} 
                                        onClick={handleFileSelect}
                                    >
                                        <div className="file-label-icon">📂</div>
                                        <div className="file-label-text">
                                            {selectedFilePath ? selectedFilePath.split('/').pop() : "Select Firmware File"}
                                        </div>
                                        <div className="file-label-subtext">
                                            {selectedFilePath ? selectedFilePath : "Supports *.bin, *.hex files"}
                                        </div>
                                    </div>
                                </div>

                                <div style={{ display: 'flex', gap: '10px', marginTop: '20px' }}>
                                    <button 
                                        className="upgrade-button"
                                        disabled={!isConnected || !selectedFilePath || isUpgrading}
                                        onClick={handleFirmwareUpgrade}
                                    >
                                        {isUpgrading ? 'Upgrading...' : 'Update Firmware'}
                                    </button>
                                    {isUpgrading && (
                                        <button 
                                            className="upgrade-button btn-cancel"
                                            onClick={handleCancelUpgrade}
                                        >
                                            Cancel
                                        </button>
                                    )}
                                    {upgradeStatus.toLowerCase().includes('fail') && !isUpgrading && (
                                         <button 
                                            className="upgrade-button btn-retry"
                                            onClick={handleFirmwareUpgrade}
                                        >
                                            Retry
                                        </button>
                                    )}
                                </div>

                                {/* Progress Indicator */}
                                {(isUpgrading || upgradeProgress > 0) && (
                                    <div className="progress-container">
                                        <div className="progress-header">
                                            <span>Progress</span>
                                            <span>{upgradeProgress}%</span>
                                        </div>
                                        <div className="progress-bar-bg">
                                            <div 
                                                className="progress-bar-fill" 
                                                style={{ width: `${upgradeProgress}%` }}
                                            ></div>
                                        </div>
                                        <div className="progress-status">{upgradeStatus}</div>
                                    </div>
                                )}
                            </div>

                            {/* Blur overlay when not connected */}
                            {!isConnected && (
                                <div className="section-disabled-overlay">
                                    <div className="overlay-message">
                                        <h4>Firmware Actions Disabled</h4>
                                        <p>Establish a serial port connection to unlock firmware features.</p>
                                    </div>
                                </div>
                            )}
                        </div>
                    </section>
                </main>
            </div>

            {/* Help Modal */}
            {showHelp && (
                <div className="modal-overlay" onClick={() => setShowHelp(false)}>
                    <div className="modal-content" onClick={(e) => e.stopPropagation()}>
                        <div className="modal-header">
                            <h3>Pumptronics User Guide</h3>
                            <button className="close-button" onClick={() => setShowHelp(false)}>&times;</button>
                        </div>
                        <div className="modal-body">
                            <h4>Overview</h4>
                            <p>Welcome to the Pumptronics System Utility. This desktop utility allows you to configure baud rates, connect to industrial pump controllers via serial interface, and update system firmware binaries securely.</p>
                            
                            <h4>Connecting to Device</h4>
                            <ul>
                                <li>Select a valid serial interface from the dropdown list (e.g. <code>COM1</code>, <code>/dev/ttyUSB0</code>).</li>
                                <li>Select the baud rate matching your controller settings (default is <code>115200 bps</code>).</li>
                                <li>Click <strong>Connect</strong>. The status indicator will turn green on a successful handshake.</li>
                            </ul>

                            <h4>Flashing Firmware</h4>
                            <ul>
                                <li>Ensure the device status shows <strong>Connected</strong>.</li>
                                <li>Click on the <strong>Select Firmware File</strong> box and pick the appropriate binary (<code>.bin</code> or <code>.hex</code>).</li>
                                <li>Click <strong>Update the firmware</strong> to start flashing. Do not interrupt connection or turn off the device during flashing.</li>
                            </ul>
                        </div>
                        <div className="modal-footer">
                            <button className="menu-button" onClick={() => setShowHelp(false)}>Close</button>
                        </div>
                    </div>
                </div>
            )}

            <Snackbar open={!!error} autoHideDuration={6000} onClose={() => setError('')}>
                <Alert onClose={() => setError('')} severity="error" sx={{ width: '100%' }}>
                    {error}
                </Alert>
            </Snackbar>
        </div>
    );
}

export default App;
