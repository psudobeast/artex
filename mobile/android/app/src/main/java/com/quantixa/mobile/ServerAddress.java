package com.quantixa.mobile;

import java.net.URI;
import java.net.URISyntaxException;
import java.util.Locale;

/** Parses the server address the user types, and compares origins. */
final class ServerAddress {
    private ServerAddress() {}

    /** Returns scheme://host[:port], or null when the input is not an http(s) address. */
    static String normalize(String input) {
        String s = input == null ? "" : input.trim();
        if (s.isEmpty()) return null;
        if (!s.contains("://")) s = "https://" + s;
        return origin(s);
    }

    static String origin(String url) {
        if (url == null) return null;
        try {
            URI u = new URI(url);
            String scheme = u.getScheme() == null ? "" : u.getScheme().toLowerCase(Locale.ROOT);
            String host = u.getHost();
            if (host == null || u.getUserInfo() != null) return null;
            if (!scheme.equals("https") && !scheme.equals("http")) return null;
            int port = u.getPort();
            if (port > 65535 || port == 0) return null;
            boolean standard = port == -1 || port == (scheme.equals("https") ? 443 : 80);
            return scheme + "://" + host.toLowerCase(Locale.ROOT) + (standard ? "" : ":" + port);
        } catch (URISyntaxException e) {
            return null;
        }
    }

    /** Maps a demo URL path to a file of the bundled static site, or null if it leaves it. */
    static String demoAsset(String path) {
        String p = path == null ? "/" : path;
        if (p.contains("..") || p.contains("\\")) return null;
        if (p.endsWith("/")) return "demo" + p + "index.html";
        String last = p.substring(p.lastIndexOf('/') + 1);
        return "demo" + p + (last.contains(".") ? "" : "/index.html");
    }

    /** A plain file name, without directories or characters the storage rejects. */
    static String fileName(String name) {
        String n = name == null ? "" : name.replaceAll("[\\\\/:*?\"<>|\\p{Cntrl}]", "_").trim();
        while (n.startsWith(".")) n = n.substring(1);
        if (n.length() > 120) n = n.substring(n.length() - 120);
        return n.isEmpty() ? "quantixa-download" : n;
    }
}
