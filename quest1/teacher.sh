export INTERVIEW_N=$(head -n 179 streets/Buckingham_Place | tail -n 1 | grep -o '[0-9]\+')
echo $INTERVIEW_N
cat interviews/interview-$INTERVIEW_N
echo $MAIN_SUSPECT