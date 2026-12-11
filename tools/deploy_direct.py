"""Run a full Rime deployment on the real user folder through rime.dll,
for when WeaselDeployer.exe is blocked (e.g. a settings window left open
as administrator). Quit WeaselServer first and start it again afterwards.

usage: python deploy_direct.py <weasel install dir>
"""

import ctypes as C
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from test_rime import Traits  # noqa: E402


def main(install_dir):
    rime = C.CDLL(os.path.join(install_dir, "rime.dll"))
    t = Traits()
    t.data_size = C.sizeof(Traits) - C.sizeof(C.c_int)
    t.shared_data_dir = os.path.join(install_dir, "data").encode()
    t.user_data_dir = os.path.join(os.environ["APPDATA"], "Rime").encode()
    t.distribution_name = "小狼毫".encode()
    t.distribution_code_name = b"Weasel"
    t.distribution_version = os.path.basename(install_dir).split("-")[-1].encode()
    t.app_name = b"rime.weasel"
    t.log_dir = os.path.join(os.environ["TEMP"], "rime.weasel").encode()
    rime.RimeSetup(C.byref(t))
    rime.RimeInitialize(C.byref(t))
    ok = rime.RimeStartMaintenance(1)
    rime.RimeJoinMaintenanceThread()
    rime.RimeFinalize()
    print("deploy", "started" if ok else "not needed")


if __name__ == "__main__":
    main(sys.argv[1])
