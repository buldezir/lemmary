import Darwin

/// What the kernel says about the Mac's processes, for telling this copy's
/// server and its llama-server from whatever else runs there.
public enum Processes {
    public static func all() -> [pid_t] {
        var pids = [pid_t](repeating: 0, count: Int(max(proc_listallpids(nil, 0), 0)) + 64)
        let count = proc_listallpids(&pids, Int32(pids.count * MemoryLayout<pid_t>.stride))
        return Array(pids.prefix(Int(max(count, 0))))
    }

    public static func path(of pid: pid_t) -> String? {
        var buffer = [CChar](repeating: 0, count: Int(MAXPATHLEN) * 4)
        guard proc_pidpath(pid, &buffer, UInt32(buffer.count)) > 0 else { return nil }
        return String(decoding: buffer.prefix { $0 != 0 }.map { UInt8(bitPattern: $0) }, as: UTF8.self)
    }

    /// Whether `pid` holds a TCP socket that listens on `port`, on whichever
    /// addresses. An answer on a port says nothing about who gives it.
    public static func listens(_ pid: pid_t, onTCPPort port: Int) -> Bool {
        let stride = MemoryLayout<proc_fdinfo>.stride
        let size = proc_pidinfo(pid, PROC_PIDLISTFDS, 0, nil, 0)
        guard size > 0 else { return false }
        var fds = [proc_fdinfo](repeating: proc_fdinfo(), count: Int(size) / stride + 16)
        let used = proc_pidinfo(pid, PROC_PIDLISTFDS, 0, &fds, Int32(fds.count * stride))
        return fds.prefix(Int(max(used, 0)) / stride).contains { fd in
            guard fd.proc_fdtype == PROX_FDTYPE_SOCKET else { return false }
            var info = socket_fdinfo()
            let size = Int32(MemoryLayout<socket_fdinfo>.size)
            guard proc_pidfdinfo(pid, fd.proc_fd, PROC_PIDFDSOCKETINFO, &info, size) == size,
                  info.psi.soi_kind == SOCKINFO_TCP else { return false }
            let tcp = info.psi.soi_proto.pri_tcp
            // The port is kept as the network has it, in the low 16 bits.
            return tcp.tcpsi_state == TSI_S_LISTEN
                && Int(UInt16(bigEndian: UInt16(truncatingIfNeeded: tcp.tcpsi_ini.insi_lport))) == port
        }
    }
}
