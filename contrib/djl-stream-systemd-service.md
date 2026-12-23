This can be any text that makes sense to you.
```
[Unit]
Description=DJL Stream
```

This is where the "functional" parts of the service live.<br />
```
[Service]
Type=simple
WorkingDirectory=[path_to_djl_stream_root_directory]
ExecStart=[path_to_djl_stream_executable]
Restart=on-failure
RestartSec=5
```
`WorkingDirectory` should be where you want the djl-stream folder to live.<br />

**Example:**<br />
```WorkingDirectory=/var/www/djl-stream```

Similarly the `ExecStart` is the actual djl-stream binary.<br />

**Example:**<br />
```ExecStart=/var/www/djl-stream/djl-stream```

```
[Install]
WantedBy=multi-user.target
```
This just means, use runlevel 3 non-graphical.


**INSTALLATION**
Create the file as `djl-stream.service` in your systemd configuration directory (typically `/etc/systemd/system/`), then reload systemd and start the service, now and at every boot:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now djl-stream
```

[djl-stream-sample.service](djl-stream-sample.service) is a stricter example that runs as its own user.

**USAGE**
`sudo systemctl start djl-stream`, `stop`, `restart` and `status` work as usual. `journalctl -u djl-stream` shows the output.
